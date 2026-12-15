//! Génère un fichier Go complet pour un Schematron.

use std::collections::BTreeMap;
use std::fmt::Write as _;
use std::path::PathBuf;

use xee_xpath_ast::ast;
use xee_xpath_ast::{Namespaces, VariableNames, XPathParserContext};
use xot::xmlname::NameStrInfo;

use crate::gox::{self, go_ident, go_str, go_ty, is_dos_node, is_positional, to_bool, Env, ExpectedType, FnSig, Gen, Ty, Var};
use crate::schematron::{CheckKind, FnItem, Schema, XslFunction};

pub struct Output {
    pub code: String,
    pub warnings: Vec<String>,
    pub total: usize,
    pub compiled: usize,
    /// Fonctions Go à écrire à la main : (signature, explication)
    pub hooks: Vec<(String, String)>,
    /// Assertions ignorées (contexte non traduisible, ou -skip-unsupported)
    pub skipped: usize,
}

/// Options de génération.
#[derive(Default)]
pub struct Options {
    /// Ne pas générer de hook pour les assertions non traduisibles : les ignorer (avec rapport).
    pub skip_unsupported: bool,
    /// xsl:function à implémenter à la main même si elles sont traduisibles (`custom:foo`).
    pub force_hooks: Vec<String>,
}

struct Unsupported {
    id: String,
    what: &'static str,
    expr: String,
    reason: String,
}

fn as_ty(as_: Option<&str>, default: Ty) -> Ty {
    let Some(a) = as_ else { return default };
    let a = a.trim();
    let many = a.ends_with('*') || a.ends_with('+');
    let base = a.trim_end_matches(['?', '*', '+']);
    match base {
        "xs:string" | "xs:anyURI" | "xs:token" | "xs:normalizedString" | "xs:untypedAtomic" | "xs:date" => {
            if many { Ty::StrSeq } else { Ty::Str }
        }
        "xs:decimal" | "xs:integer" | "xs:double" | "xs:float" | "xs:int" | "xs:long" | "xs:positiveInteger"
        | "xs:nonNegativeInteger" => {
            if many { Ty::NumSeq } else { Ty::Num }
        }
        "xs:boolean" => Ty::Bool,
        "element()" | "node()" | "document-node()" => {
            if many || a.ends_with('?') { Ty::Nodes } else { Ty::Node }
        }
        _ => default,
    }
}

fn resolve_qname(q: &str, ns: &[(String, String)]) -> (String, String, String) {
    match q.split_once(':') {
        Some((p, l)) => {
            let uri = ns.iter().rev().find(|(pp, _)| pp == p).map(|(_, u)| u.clone()).unwrap_or_default();
            (uri, l.to_string(), p.to_string())
        }
        None => (String::new(), q.to_string(), String::new()),
    }
}

fn collect_fn_vars(items: &[FnItem], out: &mut Vec<String>) {
    for it in items {
        match it {
            FnItem::Variable { name, .. } => out.push(name.clone()),
            FnItem::Choose(ws, o) => {
                for (_, b) in ws {
                    collect_fn_vars(b, out);
                }
                collect_fn_vars(o, out);
            }
            FnItem::If(_, b) => collect_fn_vars(b, out),
            FnItem::Sequence(_) => {}
        }
    }
}

pub fn compile(pkg: &str, schema: &Schema, base_dir: PathBuf, rt_import: &str, opts: &Options) -> Output {
    let mut ns = Namespaces::default();
    let pairs: Vec<(&str, &str)> = schema.namespaces.iter().map(|(p, u)| (p.as_str(), u.as_str())).collect();
    ns.add(&pairs);

    let mut var_names = VariableNames::default();
    let mut add_var = |q: &str| {
        let (uri, local, prefix) = resolve_qname(q, &schema.namespaces);
        var_names.insert(ast::Name::new(local, uri, prefix));
    };
    let all_lets = schema
        .lets
        .iter()
        .chain(schema.patterns.iter().flat_map(|p| p.lets.iter().chain(p.rules.iter().flat_map(|r| r.lets.iter()))));
    for l in all_lets {
        add_var(&l.name);
    }
    for f in &schema.functions {
        for (p, _) in &f.params {
            add_var(p);
        }
        let mut vs = vec![];
        collect_fn_vars(&f.body, &mut vs);
        for v in vs {
            add_var(&v);
        }
    }
    let parser = XPathParserContext::new(ns, var_names);
    let parse = |s: &str| parser.parse_xpath(s).map_err(|e| format!("erreur de parsing XPath : {e:?}"));

    let mut cg = Gen::new(base_dir);
    let mut warnings = vec![];
    let mut unsupported: Vec<Unsupported> = vec![];

    // ---------------------------------------------------------------- globals
    // Dans Go, tout le code accède aux variables globales via `g.` (même pendant
    // l'initialisation, les champs étant affectés dans l'ordre).
    let mut g_fields = String::new();
    let mut g_init = String::new();
    let mut global_env = Env::default();
    let mut pattern_envs: Vec<Env> = vec![];

    // Signatures des xsl:function d'abord (elles peuvent s'appeler entre elles).
    let mut fn_defs: Vec<(&XslFunction, String, Vec<(String, Ty)>, Option<Ty>)> = vec![];
    for (i, f) in schema.functions.iter().enumerate() {
        if schema.functions[i + 1..].iter().any(|g| g.name == f.name) {
            warnings.push(format!("[{pkg}] xsl:function {} définie plusieurs fois : la dernière définition est utilisée", f.name));
            continue;
        }
        let (uri, local, _) = resolve_qname(&f.name, &schema.namespaces);
        let go_name = format!("fn_{}", go_ident(&f.name));
        let params: Vec<(String, Ty)> = f.params.iter().map(|(n, a)| (n.clone(), as_ty(a.as_deref(), Ty::Str))).collect();
        let ret = f.as_.as_deref().map(|a| as_ty(Some(a), Ty::Str));
        cg.funcs.insert(
            (uri, local),
            FnSig {
                go_name: go_name.clone(),
                params: params.iter().map(|p| p.1).collect(),
                ret: ret.unwrap_or(Ty::Bool),
                hook: false,
            },
        );
        fn_defs.push((f, go_name, params, ret));
    }

    let compile_global = |cg: &mut Gen,
                              scope: &str,
                              l: &crate::schematron::Let,
                              env: &mut Env,
                              warnings: &mut Vec<String>,
                              unsupported: &mut Vec<Unsupported>,
                              g_fields: &mut String,
                              g_init: &mut String| {
        let field = format!("{scope}{}", go_ident(&l.name));
        let Some(value) = &l.value else {
            warnings.push(format!("[{pkg}] let ${} sans attribut value : ignoré", l.name));
            return;
        };
        let (_, local, _) = resolve_qname(&l.name, &schema.namespaces);
        let init_env = env.with_ctx("rt.Node(0)", Ty::Node);
        let res = parse(value).and_then(|x| cg.xpath(&x, &init_env).map(|c| (c, gox::literal_string(&x))));
        let (code, konst) = match res {
            Ok(v) => v,
            Err(e) => {
                warnings.push(format!("[{pkg}] let ${} non transpilé ({e}) : {value}", l.name));
                unsupported.push(Unsupported { id: format!("${}", l.name), what: "let", expr: value.clone(), reason: e });
                env.vars.remove(&local);
                return;
            }
        };
        let (fty, init, access) = match code.ty {
            Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => (
                format!("[]{}", match code.ty {
                    Ty::Nodes => "rt.Node",
                    Ty::NumSeq => "rt.Dec",
                    _ => "string",
                }),
                format!("rt.Collect({})", code.code),
                format!("rt.SliceSeq(g.{field})"),
            ),
            Ty::Empty => {
                env.vars.insert(local, Var::new("", Ty::Empty));
                return;
            }
            t => (go_ty(t).to_string(), code.code.clone(), format!("g.{field}")),
        };
        if code.dv != "d" {
            warnings.push(format!("[{pkg}] let ${} : nœuds d'un document externe non supportés", l.name));
            return;
        }
        let _ = writeln!(g_fields, "\t{field} {fty}");
        let _ = writeln!(g_init, "\t// ${} := {}\n\tg.{field} = {init}", l.name, value.replace('\n', " "));
        env.vars.insert(local, Var { access, ty: code.ty, const_str: konst, dv: "d".into() });
    };

    for l in &schema.lets {
        compile_global(&mut cg, "g_", l, &mut global_env, &mut warnings, &mut unsupported, &mut g_fields, &mut g_init);
    }
    // Comme dans l'implémentation XSLT de référence, les <let> de pattern sont des
    // variables globales : visibles depuis tous les patterns.
    for (pi, p) in schema.patterns.iter().enumerate() {
        for l in &p.lets {
            compile_global(&mut cg, &format!("p{pi}_"), l, &mut global_env, &mut warnings, &mut unsupported, &mut g_fields, &mut g_init);
        }
    }
    for _ in &schema.patterns {
        pattern_envs.push(global_env.clone());
    }

    // ------------------------------------------------------------ xsl:function
    // Une fonction non traduisible devient un « hook » : une fonction Go que
    // l'utilisateur écrit à la main dans le même paquet. Tant qu'elle manque,
    // `go build` échoue (rien n'est ignoré silencieusement). On itère jusqu'à
    // stabilité, car une fonction peut appeler une fonction devenue hook.
    let mut hooks: Vec<(String, String)> = vec![];
    let mut hooked: Vec<String> = vec![];
    for (f, go_name, params, ret) in &fn_defs {
        if opts.force_hooks.iter().any(|h| *h == f.name) {
            hooked.push(go_name.clone());
            let _ = (params, ret);
        }
    }
    for (_, go_name, _, _) in &fn_defs {
        if hooked.contains(go_name) {
            if let Some(s) = cg.funcs.values_mut().find(|s| s.go_name == *go_name) {
                s.hook = true;
                s.go_name = format!("ext_{}", go_name.trim_start_matches("fn_"));
            }
        }
    }
    let mut fns_code;
    loop {
        fns_code = String::new();
        let mut newly = vec![];
        for (f, go_name, params, ret) in &fn_defs {
            if hooked.contains(go_name) {
                continue;
            }
            let mut env = global_env.clone();
            let mut sig = String::from("d *rt.Doc, ix *rt.Index, g *globals");
            for (pn, pt) in params {
                let (_, local, _) = resolve_qname(pn, &schema.namespaces);
                let id = format!("p_{}", go_ident(&local));
                let _ = write!(sig, ", {id} {}", go_ty(*pt));
                env.vars.insert(local, Var::new(id, *pt));
            }
            cg.in_function = true;
            let mut ret_ty = *ret;
            let body = fn_body(&mut cg, &parse, &f.body, &env, &mut ret_ty, &schema.namespaces, 1);
            cg.in_function = false;
            match body {
                Ok(b) => {
                    let rt_ty = ret_ty.unwrap_or(Ty::Bool);
                    let _ = writeln!(
                        fns_code,
                        "// xsl:function {}\nfunc {go_name}({sig}) {} {{\n\t_, _, _ = d, ix, g\n{b}}}\n",
                        f.name,
                        go_ty(rt_ty)
                    );
                    if let Some(s) = cg.funcs.values_mut().find(|s| s.go_name == *go_name) {
                        s.ret = rt_ty;
                    }
                }
                Err(e) => newly.push((go_name.clone(), f.name.clone(), e)),
            }
        }
        if newly.is_empty() {
            break;
        }
        for (go_name, name, e) in newly {
            warnings.push(format!("[{pkg}] xsl:function {name} non traduisible ({e}) -> à implémenter à la main"));
            hooked.push(go_name);
        }
        // les hooks changent les signatures : on relance la génération des fonctions restantes
        for (_, go_name, _, _) in &fn_defs {
            if hooked.contains(go_name) {
                if let Some(s) = cg.funcs.values_mut().find(|s| s.go_name == *go_name) {
                    if !s.hook {
                        s.hook = true;
                        s.go_name = format!("ext_{}", go_name.trim_start_matches("fn_"));
                    }
                }
            }
        }
    }
    for (f, go_name, params, _) in &fn_defs {
        if !hooked.contains(go_name) {
            continue;
        }
        let sig = cg.funcs.values().find(|s| s.go_name == format!("ext_{}", go_name.trim_start_matches("fn_"))).cloned();
        let Some(sig) = sig else { continue };
        let args: Vec<String> = params
            .iter()
            .map(|(n, t)| {
                let (_, local, _) = resolve_qname(n, &schema.namespaces);
                format!("{} {}", go_ident(&local), go_ty(*t))
            })
            .collect();
        let mut doc = format!("xsl:function {}", f.name);
        for it in &f.body {
            if let FnItem::Sequence(sel) = it {
                doc.push_str(&format!(" — sequence: {}", sel.split_whitespace().collect::<Vec<_>>().join(" ")));
            }
        }
        hooks.push((format!("func {}(d *rt.Doc, {}) {}", sig.go_name, args.join(", "), go_ty(sig.ret)), doc));
    }
    let mut skipped = 0usize;

    // ------------------------------------------------------------------ rules
    let mut total = 0;
    let mut compiled = 0;
    let mut fns = String::new();
    let mut dispatch: Vec<Vec<(Vec<Option<u16>>, usize)>> = vec![];
    let mut rule_idx = 0usize;

    for (pi, p) in schema.patterns.iter().enumerate() {
        let mut entries = vec![];
        let penv = &pattern_envs[pi];
        cg.hoist_env = Some(penv.with_ctx("rt.Node(0)", Ty::Node));
        for rule in &p.rules {
            rule_idx += 1;
            let ri = rule_idx;
            let ids: Vec<&str> = rule.checks.iter().map(|c| c.id.as_str()).collect();
            total += rule.checks.len();

            let matcher = parse(&rule.context).and_then(|x| context_matcher(&x, &mut cg, penv));
            let (keys, mcode) = match matcher {
                Ok(m) => m,
                Err(e) => {
                    warnings.push(format!("[{pkg}] contexte non transpilé ({e}) : {} — règles {ids:?} ignorées", rule.context));
                    let _ = writeln!(fns, "// TODO: fallback pour la règle de contexte {} ({e})", rule.context.replace('\n', " "));
                    for c in &rule.checks {
                        skipped += 1;
                        unsupported.push(Unsupported { id: c.id.clone(), what: "context", expr: rule.context.clone(), reason: e.clone() });
                    }
                    continue;
                }
            };

            let mut body = String::new();
            let mut env = penv.with_ctx("c0", Ty::Node);
            for l in &rule.lets {
                let Some(value) = &l.value else { continue };
                let (_, local, _) = resolve_qname(&l.name, &schema.namespaces);
                let name = format!("v_{}", go_ident(&local));
                match parse(value).and_then(|x| cg.xpath(&x, &env).map(|c| (c, gox::literal_string(&x)))) {
                    Ok((code, _)) if code.ty == Ty::Empty => {
                        env.vars.insert(local, Var::new("", Ty::Empty));
                    }
                    Ok((code, konst)) => {
                        let _ = writeln!(body, "\t// ${} := {}\n\t{name} := {}\n\t_ = {name}", l.name, value.replace('\n', " "), code.code);
                        env.vars.insert(local, Var { access: name, ty: code.ty, const_str: konst, dv: code.dv });
                    }
                    Err(e) => {
                        warnings.push(format!("[{pkg}] let ${} non transpilé ({e}) : {value}", l.name));
                        env.vars.remove(&local);
                    }
                }
            }
            for chk in &rule.checks {
                let res = parse(&chk.test).and_then(|x| cg.xpath(&x, &env)).and_then(|x| cg.coerce(x, ExpectedType::Bool));
                match res {
                    Ok(t) => {
                        compiled += 1;
                        let cond = if chk.kind == CheckKind::Assert { format!("!({})", t.code) } else { t.code };
                        let _ = writeln!(
                            body,
                            "\t// [{}] {}\n\tif {cond} {{\n\t\t*out = append(*out, rt.ValidationError{{ID: {}, Flag: {}, Message: {}, Location: d.Location(c0)}})\n\t}}",
                            chk.id,
                            chk.test.replace('\n', " "),
                            go_str(&chk.id),
                            go_str(&chk.flag),
                            go_str(&chk.message)
                        );
                    }
                    Err(e) if !opts.skip_unsupported => {
                        // hook : extRule_<ID>(d, nœud de contexte) renvoie la valeur du test
                        let hook = format!("extRule_{}_r{ri}", go_ident(&chk.id));
                        warnings.push(format!("[{pkg}] {} non traduisible ({e}) -> {hook} à implémenter : {}", chk.id, chk.test));
                        let cond = if chk.kind == CheckKind::Assert { format!("!{hook}(d, c0)") } else { format!("{hook}(d, c0)") };
                        let _ = writeln!(
                            body,
                            "\t// [{}] implémentation manuelle ({e})\n\tif {cond} {{\n\t\t*out = append(*out, rt.ValidationError{{ID: {}, Flag: {}, Message: {}, Location: d.Location(c0)}})\n\t}}",
                            chk.id,
                            go_str(&chk.id),
                            go_str(&chk.flag),
                            go_str(&chk.message)
                        );
                        hooks.push((
                            format!("func {hook}(d *rt.Doc, ctx rt.Node) bool"),
                            format!("[{}] contexte `{}` — test: {}", chk.id, rule.context.split_whitespace().collect::<Vec<_>>().join(" "), chk.test.split_whitespace().collect::<Vec<_>>().join(" ")),
                        ));
                    }
                    Err(e) => {
                        skipped += 1;
                        warnings.push(format!("[{pkg}] {} IGNORÉE ({e}) : {}", chk.id, chk.test));
                        let _ = writeln!(body, "\t// TODO: règle {} ignorée ({e})\n\t//   test = {}", chk.id, chk.test.replace('\n', " "));
                        unsupported.push(Unsupported { id: chk.id.clone(), what: "assert", expr: chk.test.clone(), reason: e });
                    }
                }
            }
            let _ = writeln!(
                fns,
                "// contexte : {}\nfunc m{ri}(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {{\n\t_, _, _ = d, ix, g\n\treturn {mcode}\n}}\n",
                rule.context.replace('\n', " ")
            );
            let _ = writeln!(
                fns,
                "func r{ri}(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {{\n\t_, _, _ = d, ix, g\n{body}}}\n"
            );
            entries.push((keys, ri));
        }
        dispatch.push(entries);
    }
    cg.hoist_env = None;

    // --------------------------------------------------------------- hoisting
    let mut h_fields = String::new();
    let mut h_fns = String::new();
    for (f, ty, code) in &cg.hoisted {
        let (t, mat, acc) = match ty {
            Ty::Nodes => ("[]rt.Node", format!("rt.Collect({code})"), format!("rt.SliceSeq(g.{f}v)")),
            Ty::Attrs | Ty::StrSeq => ("[]string", format!("rt.Collect({code})"), format!("rt.SliceSeq(g.{f}v)")),
            Ty::NumSeq => ("[]rt.Dec", format!("rt.Collect({code})"), format!("rt.SliceSeq(g.{f}v)")),
            t => (go_ty(*t), code.clone(), format!("g.{f}v")),
        };
        let _ = writeln!(h_fields, "\t{f}v  {t}\n\t{f}ok bool");
        let _ = writeln!(
            h_fns,
            "func (g *globals) {f}() {} {{\n\tif !g.{f}ok {{\n\t\td, ix := g.d, g.ix\n\t\t_, _ = d, ix\n\t\tg.{f}v = {mat}\n\t\tg.{f}ok = true\n\t}}\n\treturn {acc}\n}}\n",
            go_ty(*ty)
        );
    }

    // --------------------------------------------------------------- dispatch
    let mut disp = String::new();
    for (pi, entries) in dispatch.iter().enumerate() {
        if entries.is_empty() {
            continue;
        }
        let mut names: BTreeMap<u16, Vec<usize>> = BTreeMap::new();
        for (keys, _) in entries {
            for k in keys.iter().flatten() {
                names.entry(*k).or_default();
            }
        }
        for (name, list) in names.iter_mut() {
            for (keys, ri) in entries {
                if keys.iter().any(|k| *k == Some(*name) || k.is_none()) {
                    list.push(*ri);
                }
            }
        }
        let wildcard: Vec<usize> =
            entries.iter().filter(|(k, _)| k.iter().any(|k| k.is_none())).map(|(_, ri)| *ri).collect();
        let chain = |rules: &[usize]| -> String {
            rules
                .iter()
                .map(|ri| format!("if m{ri}(d, ix, g, n) {{\n\t\t\tr{ri}(d, ix, g, n, out)\n\t\t}}"))
                .collect::<Vec<_>>()
                .join(" else ")
        };
        let _ = writeln!(disp, "\t// pattern {:?}\n\tswitch code {{", schema.patterns[pi].id);
        for (name, list) in &names {
            let _ = writeln!(disp, "\tcase {name}:\n\t\t{}", chain(list));
        }
        if !wildcard.is_empty() {
            let _ = writeln!(disp, "\tdefault:\n\t\t{}", chain(&wildcard));
        }
        let _ = writeln!(disp, "\t}}");
    }

    // ----------------------------------------------------------------- fichier
    let mut out = String::new();
    let _ = writeln!(
        out,
        "// Code généré par sch2go — NE PAS MODIFIER.\n\npackage {pkg}\n\nimport (\n\t\"iter\"\n\t\"regexp\"\n\t\"strings\"\n\t\"sync\"\n\n\trt \"{rt_import}\"\n)\n\nvar (\n\t_ = strings.Contains\n\t_ = regexp.MustCompile\n\t_ iter.Seq[int]\n\t_ sync.Once\n)\n"
    );
    let _ = writeln!(out, "const (\n\tAssertsTotal    = {total}\n\tAssertsCompiled = {compiled}\n)\n");
    let _ = writeln!(out, "// Unsupported liste ce que le générateur n'a pas pu traduire.\nvar Unsupported = []rt.Unsupported{{");
    for u in &unsupported {
        let _ = writeln!(
            out,
            "\t{{ID: {}, What: {}, Expr: {}, Reason: {}}},",
            go_str(&u.id),
            go_str(u.what),
            go_str(&u.expr),
            go_str(&u.reason)
        );
    }
    let _ = writeln!(out, "}}\n");
    for (name, pat) in &cg.regexes {
        let _ = writeln!(out, "var {name} = regexp.MustCompile({})", go_str(pat));
    }
    for (var, file, content) in &cg.docs {
        let _ = writeln!(
            out,
            "\n// document({}) embarqué à la génération\nvar {var} = sync.OnceValue(func() *rt.Doc {{\n\td, err := rt.ParseString({})\n\tif err != nil {{\n\t\tpanic(err)\n\t}}\n\treturn d\n}})",
            go_str(file),
            go_str(content)
        );
    }
    let names = std::mem::take(&mut cg.names);
    let mut by_local: BTreeMap<&str, Vec<(usize, &str)>> = BTreeMap::new();
    for (i, (ns, l)) in names.iter().enumerate() {
        by_local.entry(l.as_str()).or_default().push((i + 1, ns.as_str()));
    }
    let _ = writeln!(out, "\n// nameCode : code entier de chaque nom qualifié utilisé par les règles.\nfunc nameCode(ns, local string) uint16 {{\n\tswitch local {{");
    for (l, v) in &by_local {
        let _ = writeln!(out, "\tcase {}:", go_str(l));
        for (code, ns) in v {
            let _ = writeln!(out, "\t\tif ns == {} {{\n\t\t\treturn {code}\n\t\t}}", go_str(ns));
        }
    }
    let _ = writeln!(out, "\t}}\n\treturn 0\n}}\n");
    let _ = writeln!(
        out,
        "type globals struct {{\n\td  *rt.Doc\n\tix *rt.Index\n{g_fields}{h_fields}}}\n\nfunc newGlobals(d *rt.Doc, ix *rt.Index) *globals {{\n\tg := &globals{{d: d, ix: ix}}\n{g_init}\treturn g\n}}\n"
    );
    out.push_str(&h_fns);
    out.push_str(&fns_code);
    out.push_str(&fns);
    let _ = writeln!(
        out,
        "func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {{\n\tcode := ix.Code(n)\n\t_ = code\n{disp}}}\n"
    );
    out.push_str(
        "// Validate valide un document parsé, en une seule passe sur ses éléments.\n\
func Validate(d *rt.Doc) []rt.ValidationError {\n\
\tix := rt.NewIndex(d, nameCode)\n\
\tg := newGlobals(d, ix)\n\
\tvar out []rt.ValidationError\n\
\tfor n := rt.Node(1); int(n) < d.Len(); n++ {\n\
\t\tif d.IsElem(n) {\n\
\t\t\tdispatch(d, ix, g, n, &out)\n\
\t\t}\n\
\t}\n\
\treturn out\n\
}\n\n\
// ValidateBytes : parse + Validate.\n\
func ValidateBytes(xml []byte) ([]rt.ValidationError, error) {\n\
\td, err := rt.Parse(xml)\n\
\tif err != nil {\n\
\t\treturn nil, err\n\
\t}\n\
\treturn Validate(d), nil\n\
}\n",
    );
    Output { code: out, warnings, total, compiled, hooks, skipped }
}

/// Corps Go d'une xsl:function. Renvoie le code (avec `return`).
fn fn_body(
    cg: &mut Gen,
    parse: &dyn Fn(&str) -> Result<ast::XPath, String>,
    items: &[FnItem],
    env: &Env,
    ret: &mut Option<Ty>,
    nss: &[(String, String)],
    depth: usize,
) -> Result<String, String> {
    let ind = "\t".repeat(depth);
    let mut env = env.clone();
    let mut out = String::new();
    let mut terminated = false;
    for it in items {
        match it {
            FnItem::Variable { name, select, text, as_ } => {
                let (_, local, _) = resolve_qname(name, nss);
                let id = cg.fresh(&format!("v_{}_", go_ident(&local)));
                let (code, konst) = match select {
                    Some(s) => {
                        let x = parse(s)?;
                        let k = gox::literal_string(&x);
                        let mut code = cg.xpath(&x, &env)?;
                        if as_.is_some() {
                            let t = as_ty(as_.as_deref(), code.ty);
                            code = cg.coerce_ty(code, t)?;
                        }
                        (code, k)
                    }
                    None => (gox::Code { ty: Ty::Str, code: go_str(text), dv: "d".into() }, Some(text.clone())),
                };
                if code.ty == Ty::Empty {
                    env.vars.insert(local, Var::new("", Ty::Empty));
                    continue;
                }
                let _ = writeln!(out, "{ind}{id} := {}\n{ind}_ = {id}", code.code);
                env.vars.insert(local, Var { access: id, ty: code.ty, const_str: konst, dv: code.dv });
            }
            FnItem::Sequence(sel) => {
                let x = cg.xpath(&parse(sel)?, &env)?;
                let t = ret.unwrap_or(if x.ty == Ty::Empty { Ty::Bool } else { x.ty });
                *ret = Some(t);
                let v = cg.coerce_ty(x, t)?;
                let _ = writeln!(out, "{ind}return {}", v.code);
                terminated = true;
                break;
            }
            FnItem::Choose(whens, other) => {
                for (i, (test, body)) in whens.iter().enumerate() {
                    let cnd = cg.xpath(&parse(test)?, &env)?;
                    let b = fn_body(cg, parse, body, &env, ret, nss, depth + 1)?;
                    let kw = if i == 0 { format!("{ind}if") } else { " else if".to_string() };
                    let _ = write!(out, "{kw} {} {{\n{b}{ind}}}", to_bool(&cnd));
                }
                let b = fn_body(cg, parse, other, &env, ret, nss, depth + 1)?;
                let _ = writeln!(out, " else {{\n{b}{ind}}}");
                terminated = true;
                break;
            }
            FnItem::If(test, body) => {
                let cnd = cg.xpath(&parse(test)?, &env)?;
                let b = fn_body(cg, parse, body, &env, ret, nss, depth + 1)?;
                let _ = writeln!(out, "{ind}if {} {{\n{b}{ind}}}", to_bool(&cnd));
            }
        }
    }
    if !terminated {
        let t = ret.unwrap_or(Ty::Bool);
        *ret = Some(t);
        let zero = match t {
            Ty::Bool => "false",
            Ty::Str => "\"\"",
            Ty::Num => "rt.Dec{}",
            Ty::Node => "rt.Node(0)",
            Ty::Nodes => "rt.Empty[rt.Node]()",
            Ty::NumSeq => "rt.Empty[rt.Dec]()",
            _ => "rt.Empty[string]()",
        };
        let _ = writeln!(out, "{ind}return {zero}");
    }
    Ok(out)
}

// ---------------------------------------------------------------------------
// Matchers de contexte
// ---------------------------------------------------------------------------

/// Alternative d'un motif : chemin + prédicats supplémentaires sur le nœud final.
type Alt = (ast::PathExpr, Vec<ast::Expr>);

/// Développe les étapes `(X | Y)[p]` d'un chemin de motif en alternatives :
/// `(A | B)/(C | D)` -> `A/C | A/D | B/C | B/D`.
fn expand_steps(steps: &[ast::StepExprS]) -> Result<Vec<Vec<ast::StepExprS>>, String> {
    let mut acc: Vec<Vec<ast::StepExprS>> = vec![vec![]];
    for st in steps {
        let union = match &st.value {
            ast::StepExpr::PrimaryExpr(pe) => match &pe.value {
                ast::PrimaryExpr::Expr(e) => Some((e, &[][..])),
                _ => None,
            },
            ast::StepExpr::PostfixExpr { primary, postfixes } => match &primary.value {
                ast::PrimaryExpr::Expr(e) => Some((e, postfixes.as_slice())),
                _ => None,
            },
            _ => None,
        };
        let Some((e, posts)) = union else {
            for a in acc.iter_mut() {
                a.push(st.clone());
            }
            continue;
        };
        let Some(e) = &e.value else { return Err("() dans un motif".into()) };
        let mut inner: Vec<ast::PathExpr> = vec![];
        for s in &e.0 {
            collect_paths(&s.value, &mut inner)?;
        }
        let mut alts: Vec<Vec<ast::StepExprS>> = vec![];
        for path in inner {
            for mut steps in expand_steps(&path.steps)? {
                for pf in posts {
                    let ast::Postfix::Predicate(pe) = pf else { return Err("postfix non supporté dans un motif".into()) };
                    match steps.last_mut().map(|s| &mut s.value) {
                        Some(ast::StepExpr::AxisStep(ax)) => ax.predicates.push(pe.clone()),
                        _ => return Err("prédicat sur une étape non-axe dans un motif".into()),
                    }
                }
                alts.push(steps);
            }
        }
        let mut next = vec![];
        for a in &acc {
            for b in &alts {
                let mut v = a.clone();
                v.extend(b.iter().cloned());
                next.push(v);
            }
        }
        acc = next;
    }
    Ok(acc)
}

fn collect_paths(e: &ast::ExprSingle, out: &mut Vec<ast::PathExpr>) -> Result<(), String> {
    match e {
        ast::ExprSingle::Path(p) => out.push(p.clone()),
        ast::ExprSingle::Binary(b) if b.operator == ast::BinaryOperator::Union => {
            out.push(b.left.clone());
            out.push(b.right.clone());
        }
        _ => return Err("motif de contexte non supporté".into()),
    }
    Ok(())
}

fn collect_alts(p: &ast::PathExpr, out: &mut Vec<Alt>) -> Result<(), String> {
    for steps in expand_steps(&p.steps)? {
        out.push((ast::PathExpr { steps }, vec![]));
    }
    Ok(())
}

fn collect_single(e: &ast::ExprSingle, out: &mut Vec<Alt>) -> Result<(), String> {
    match e {
        ast::ExprSingle::Path(p) => collect_alts(p, out),
        ast::ExprSingle::Binary(b) if b.operator == ast::BinaryOperator::Union => {
            collect_alts(&b.left, out)?;
            collect_alts(&b.right, out)
        }
        _ => Err("motif de contexte non supporté".into()),
    }
}

fn context_matcher(x: &ast::XPath, cg: &mut Gen, env: &Env) -> Result<(Vec<Option<u16>>, String), String> {
    let mut alts = vec![];
    for s in &x.0.value.0 {
        collect_single(&s.value, &mut alts)?;
    }
    let mut keys = vec![];
    let mut codes = vec![];
    for (a, extra) in alts {
        let key = match a.steps.last().map(|s| &s.value) {
            Some(ast::StepExpr::AxisStep(ax)) => match &ax.node_test {
                ast::NodeTest::NameTest(ast::NameTest::Name(n)) => Some(cg.name_code(n.value.namespace(), n.value.local_name())),
                _ => None,
            },
            _ => None,
        };
        keys.push(key);
        let mut code = match_steps(&a.steps, "node", cg, env)?;
        for p in &extra {
            if is_positional(p) {
                return Err("prédicat positionnel dans un motif".into());
            }
            let x = cg.single_expr(p, &env.with_ctx("node", Ty::Node))?;
            code = format!("({code} && {})", to_bool(&x));
        }
        codes.push(code);
    }
    Ok((keys, codes.join(" || ")))
}

fn is_root_step(s: &ast::StepExpr) -> bool {
    matches!(s, ast::StepExpr::PrimaryExpr(pe)
        if matches!(&pe.value, ast::PrimaryExpr::FunctionCall(f) if f.name.value.local_name() == "root"))
}

fn match_steps(steps: &[ast::StepExprS], cur: &str, cg: &mut Gen, env: &Env) -> Result<String, String> {
    let Some((last, rest)) = steps.split_last() else { return Ok("true".into()) };
    if is_root_step(&last.value) {
        return if rest.is_empty() { Ok(format!("({cur} == 0)")) } else { Err("motif invalide".into()) };
    }
    let ast::StepExpr::AxisStep(ax) = &last.value else {
        return Err("étape de motif non supportée".into());
    };
    if ax.axis != ast::Axis::Child {
        return Err(format!("axe {:?} dans un motif", ax.axis));
    }
    let f = gox::node_filter(&ax.node_test)?;
    let mut conds = vec![match f {
        gox::Filter::Any | gox::Filter::Text => return Err("test de nœud non supporté dans un motif".into()),
        f => cg.filter_cond(&f, cur, "d"),
    }];
    for p in &ax.predicates {
        if is_positional(&p.value) {
            return Err("prédicat positionnel dans un motif".into());
        }
        let x = cg.single_expr(&p.value, &env.with_ctx(cur, Ty::Node))?;
        conds.push(to_bool(&x));
    }
    if let Some((prev, rest2)) = rest.split_last() {
        let prev_dos = matches!(&prev.value, ast::StepExpr::AxisStep(a) if is_dos_node(a));
        if prev_dos {
            if !(rest2.is_empty() || (rest2.len() == 1 && is_root_step(&rest2[0].value))) {
                let a = cg.fresh("a");
                let inner = match_steps(rest2, &a, cg, env)?;
                conds.push(format!("rt.Any(d.Ancestors({cur}, false), func({a} rt.Node) bool {{ return {inner} }})"));
            }
        } else {
            let p = cg.fresh("p");
            let inner = match_steps(rest, &p, cg, env)?;
            conds.push(format!("func() bool {{ {p}, ok := d.Parent({cur}); return ok && {inner} }}()"));
        }
    }
    Ok(format!("({})", conds.join(" && ")))
}
