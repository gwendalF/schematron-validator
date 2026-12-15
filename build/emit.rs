//! Génération d'un module Rust complet pour un fichier Schematron :
//! variables globales, une fonction par règle, des matchers de contexte
//! et une fonction de dispatch appelée une fois par élément.

use std::collections::BTreeMap;
use std::fmt::Write as _;

use xee_xpath_ast::ast;
use xot::xmlname::NameStrInfo;
use xee_xpath_ast::{Namespaces, VariableNames, XPathParserContext};

use crate::schematron::{CheckKind, FnItem, Schema};
use crate::xpath::{self, bind_local, is_dos_node, is_positional, to_bool, Env, ExpectedType, Gen, Ty, Var};

pub struct Compiled {
    pub code: String,
    pub warnings: Vec<String>,
    pub total: usize,
    pub compiled: usize,
    /// Fonctions à écrire à la main dans `src/ext_hooks.rs` : (signature, explication)
    pub hooks: Vec<(String, String)>,
    /// Assertions ignorées (contexte non traduisible, ou SCH_SKIP_UNSUPPORTED=1)
    pub skipped: usize,
}

/// Fonctions de règle et de matcher identiques entre modules : générées une seule fois dans
/// `generated::shared`. Une fonction n'est partageable que si son corps ne dépend d'aucun élément
/// propre à son module (champs de `Globals` autres que `root`/`index`, chemins hissés, regex,
/// documents externes, fonctions `xsl:function`, hooks) ; les codes de noms sont globaux
/// (une seule table pour tout le build), donc un même corps veut dire la même chose partout.
#[derive(Default)]
pub struct Shared {
    /// (chemin relatif de la fonction dans `shared`, texte complet de la fonction)
    fns: Vec<String>,
    by_body: std::collections::HashMap<String, String>,
    /// occurrences enregistrées (partagées ou non) : pour le rapport
    pub requested: usize,
    pub shared_requested: usize,
}

const SHARED_CHUNK: usize = 24;

impl Shared {
    fn shareable(body: &str) -> bool {
        static FORBIDDEN: std::sync::OnceLock<regex::Regex> = std::sync::OnceLock::new();
        let re = FORBIDDEN.get_or_init(|| {
            regex::Regex::new(r"\b(?:hoist_|ext_doc_|fn_|RE_)|ext_hooks|\bg\.(?:[^ir]|i[^n]|r[^o]|index\w|root\w)|\b[A-Z][A-Z0-9_]{2,}\b").unwrap()
        });
        // on ignore commentaires et littéraux de chaîne (le XPath d'origine y est recopié)
        let mut code = String::with_capacity(body.len());
        for line in body.lines().filter(|l| !l.trim_start().starts_with("//")) {
            let mut in_str = false;
            let mut chars = line.chars();
            while let Some(c) = chars.next() {
                match c {
                    '\\' if in_str => {
                        chars.next();
                    }
                    '"' => in_str = !in_str,
                    _ if !in_str => code.push(c),
                    _ => {}
                }
            }
            code.push('\n');
        }
        !re.is_match(&code)
    }

    /// Enregistre une fonction `kind` (`m` : matcher de contexte, `r` : règle). Renvoie le chemin
    /// d'appel depuis un module (`super::shared::c0::s12`), ou `None` si elle reste dans le module.
    fn register(&mut self, kind: char, doc: &str, body: &str) -> Option<String> {
        self.requested += 1;
        if !Self::shareable(body) {
            return None;
        }
        self.shared_requested += 1;
        let key = format!("{kind}{body}");
        if let Some(p) = self.by_body.get(&key) {
            return Some(p.clone());
        }
        let n = self.fns.len();
        let name = format!("s{n}");
        let text = if kind == 'm' {
            format!("/// contexte : {doc}\n#[inline]\npub fn {name}<'a, 'i: 'a>(node: Node<'a, 'i>, g: &rt::Base<'a, 'i>) -> bool {{\n{body}}}\n")
        } else {
            format!("#[inline(never)]\npub fn {name}<'a, 'i: 'a>(c0: Node<'a, 'i>, g: &rt::Base<'a, 'i>, out: &mut Vec<ValidationError>) {{\n{body}}}\n")
        };
        self.fns.push(text);
        let path = format!("super::shared::c{}::{name}", n / SHARED_CHUNK);
        self.by_body.insert(key, path.clone());
        Some(path)
    }

    pub fn distinct(&self) -> usize {
        self.fns.len()
    }

    /// Le module `shared` (à placer une fois dans le fichier généré).
    pub fn code(&self) -> String {
        let mut out = String::from(
            "#[allow(unused, non_snake_case, clippy::all)]\npub mod shared {\nuse std::borrow::Cow;\nuse roxmltree::Node;\nuse rust_decimal::Decimal;\nuse crate::runtime as rt;\nuse crate::runtime::ValidationError;\n\n",
        );
        for (k, chunk) in self.fns.chunks(SHARED_CHUNK).enumerate() {
            let _ = writeln!(out, "pub mod c{k} {{\nuse super::*;\n{}}}\n", chunk.join("\n"));
        }
        out.push_str("}\n\n");
        out
    }
}

pub struct Options {
    /// Ignorer (avec rapport) les assertions non traduisibles au lieu de générer des hooks.
    pub skip_unsupported: bool,
    /// Dossier du .sch (pour `document('...')`).
    pub base_dir: std::path::PathBuf,
}

/// Résout `prefixe:local` -> (uri, local, prefixe) avec les namespaces du schéma.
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

fn as_ty(as_: Option<&str>, default: Ty) -> Ty {
    let Some(a) = as_ else { return default };
    let a = a.trim();
    let many = a.ends_with('*') || a.ends_with('+');
    match a.trim_end_matches(['?', '*', '+']) {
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

/// Type Rust d'un paramètre de fonction.
fn param_ty(t: Ty) -> &'static str {
    match t {
        Ty::Str => "Cow<'a, str>",
        Ty::Num => "Option<Decimal>",
        Ty::Bool => "bool",
        Ty::Node => "Node<'a, 'i>",
        Ty::Nodes => "impl Iterator<Item = Node<'a, 'i>> + Clone",
        Ty::StrSeq | Ty::Attrs => "impl Iterator<Item = Cow<'a, str>> + Clone",
        Ty::NumSeq => "impl Iterator<Item = Option<Decimal>> + Clone",
        Ty::Empty => "()",
    }
}

/// Type Rust d'une valeur de retour de fonction (séquences matérialisées).
fn ret_ty(t: Ty) -> &'static str {
    match t {
        Ty::Str => "Cow<'a, str>",
        Ty::Num => "Option<Decimal>",
        Ty::Bool => "bool",
        Ty::Node => "Node<'a, 'i>",
        Ty::Nodes => "std::vec::IntoIter<Node<'a, 'i>>",
        Ty::StrSeq | Ty::Attrs => "std::vec::IntoIter<Cow<'a, str>>",
        Ty::NumSeq => "std::vec::IntoIter<Option<Decimal>>",
        Ty::Empty => "()",
    }
}

fn ret_expr(code: &str, t: Ty) -> String {
    match t {
        Ty::Nodes | Ty::StrSeq | Ty::Attrs | Ty::NumSeq => format!("({code}).collect::<Vec<_>>().into_iter()"),
        _ => code.to_string(),
    }
}

/// Corps Rust d'une xsl:function (instructions + `return`).
fn fn_body(
    cg: &mut Gen,
    parse: &dyn Fn(&str) -> Result<ast::XPath, String>,
    items: &[FnItem],
    env: &Env,
    ret: &mut Option<Ty>,
    nss: &[(String, String)],
) -> Result<String, String> {
    let mut env = env.clone();
    let mut out = String::new();
    let mut terminated = false;
    for it in items {
        match it {
            FnItem::Variable { name, select, text, as_ } => {
                let (_, local, _) = resolve_qname(name, nss);
                let id = cg.fresh(&format!("v_{}_", rust_ident(&local)));
                let (code, konst) = match select {
                    Some(sel) => {
                        let x = parse(sel)?;
                        let k = xpath::literal_string(&x);
                        let mut code = cg.xpath(&x, &env)?;
                        if as_.is_some() {
                            let t = as_ty(as_.as_deref(), code.ty);
                            code = cg.coerce_ty(code, t)?;
                        }
                        (code, k)
                    }
                    None => (
                        xpath::Code { ty: Ty::Str, code: format!("Cow::<'a, str>::Borrowed({text:?})"), foreign: false },
                        Some(text.clone()),
                    ),
                };
                if code.ty == Ty::Empty {
                    env.vars.insert(local, Var::new("()", Ty::Empty));
                    continue;
                }
                let (bind, access) = bind_local(&id, &code);
                let _ = writeln!(out, "    {bind}");
                env.vars.insert(local, Var { access, ty: code.ty, const_str: konst, foreign: code.foreign });
            }
            FnItem::Sequence(sel) => {
                let x = cg.xpath(&parse(sel)?, &env)?;
                let t = ret.unwrap_or(if x.ty == Ty::Empty { Ty::Bool } else { x.ty });
                *ret = Some(t);
                let v = cg.coerce_ty(x, t)?;
                let _ = writeln!(out, "    return {};", ret_expr(&v.code, t));
                terminated = true;
                break;
            }
            FnItem::Choose(whens, other) => {
                for (i, (test, body)) in whens.iter().enumerate() {
                    let cnd = cg.xpath(&parse(test)?, &env)?;
                    let b = fn_body(cg, parse, body, &env, ret, nss)?;
                    let kw = if i == 0 { "    if" } else { " else if" };
                    let _ = write!(out, "{kw} {} {{\n{b}    }}", to_bool(&cnd));
                }
                let b = fn_body(cg, parse, other, &env, ret, nss)?;
                let _ = writeln!(out, " else {{\n{b}    }}");
                terminated = true;
                break;
            }
            FnItem::If(test, body) => {
                let cnd = cg.xpath(&parse(test)?, &env)?;
                let b = fn_body(cg, parse, body, &env, ret, nss)?;
                let _ = writeln!(out, "    if {} {{\n{b}    }}", to_bool(&cnd));
            }
        }
    }
    if !terminated {
        let t = ret.unwrap_or(Ty::Bool);
        *ret = Some(t);
        let zero = match t {
            Ty::Bool => "false",
            Ty::Str => "Cow::Borrowed(\"\")",
            Ty::Num => "None",
            _ => "Vec::new().into_iter()",
        };
        let _ = writeln!(out, "    return {zero};");
    }
    Ok(out)
}


struct Unsupported {
    id: String,
    what: &'static str,
    expr: String,
    reason: String,
}

fn rust_ident(s: &str) -> String {
    s.chars().map(|c| if c.is_ascii_alphanumeric() { c } else { '_' }).collect()
}

pub fn compile(module: &str, schema: &Schema, opts: &Options, shared: &mut Shared) -> Compiled {
    let mut ns = Namespaces::default();
    let pairs: Vec<(&str, &str)> = schema.namespaces.iter().map(|(p, u)| (p.as_str(), u.as_str())).collect();
    ns.add(&pairs);

    // Toutes les variables <let> doivent être connues du parseur (sinon il les renomme).
    let mut var_names = VariableNames::default();
    let all_lets = schema
        .lets
        .iter()
        .chain(schema.patterns.iter().flat_map(|p| p.lets.iter().chain(p.rules.iter().flat_map(|r| r.lets.iter()))));
    let mut add_var = |q: &str| {
        let (uri, local, prefix) = resolve_qname(q, &schema.namespaces);
        var_names.insert(ast::Name::new(local, uri, prefix));
    };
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
    let local_of = |q: &str| resolve_qname(q, &schema.namespaces).1;

    let mut cg = Gen::new();
    cg.base_dir = opts.base_dir.clone();
    let mut warnings = vec![];
    let mut unsupported: Vec<Unsupported> = vec![];
    let mut out = String::new();

    // -------------------------------------------------------------- globals
    let mut g_fields = String::new(); // déclarations de champs
    let mut g_body = String::new(); // corps de globals()
    let mut g_init = String::new(); // construction de la struct
    let mut global_env_init = Env { ctx: Some(("c0".into(), Ty::Node)), ..Default::default() };
    let mut global_env_rules = Env::default();
    let mut pattern_envs: Vec<(Env, Env)> = vec![];

    // ------------------------------------------------------------ xsl:function
    // Une fonction non traduisible devient un « hook » : une fonction Rust à écrire à
    // la main dans `src/ext_hooks.rs` (module `ext_hooks::<module>`). Tant qu'elle
    // manque, la compilation échoue : rien n'est ignoré silencieusement.
    // Les fonctions reçoivent l'index du document (`ix`) mais pas les variables
    // globales du schéma (une fonction qui en a besoin devient un hook).
    let mut hooks: Vec<(String, String)> = vec![];
    let mut fn_defs = vec![];
    for (i, f) in schema.functions.iter().enumerate() {
        if schema.functions[i + 1..].iter().any(|g| g.name == f.name) {
            warnings.push(format!("[{module}] xsl:function {} définie plusieurs fois : la dernière est utilisée", f.name));
            continue;
        }
        let (uri, local, _) = resolve_qname(&f.name, &schema.namespaces);
        let rust_name = format!("fn_{}", rust_ident(&f.name));
        let params: Vec<(String, Ty)> = f.params.iter().map(|(n, a)| (n.clone(), as_ty(a.as_deref(), Ty::Str))).collect();
        let ret = f.as_.as_deref().map(|a| as_ty(Some(a), Ty::Str));
        cg.funcs.insert(
            (uri, local),
            xpath::FnSig {
                rust_name: rust_name.clone(),
                params: params.iter().map(|p| p.1).collect(),
                ret: ret.unwrap_or(Ty::Bool),
                hook: false,
            },
        );
        fn_defs.push((f, rust_name, params, ret));
    }
    let hook_path = |name: &str| format!("crate::ext_hooks::{module}::{}", name.replacen("fn_", "ext_", 1));
    let mut hooked: Vec<String> = vec![];
    let mut fns_xsl;
    loop {
        fns_xsl = String::new();
        let mut newly = vec![];
        for (f, rust_name, params, ret) in &fn_defs {
            if hooked.contains(rust_name) {
                continue;
            }
            let mut env = Env::default();
            let mut sig = String::from("ix: &'a rt::DocIndex");
            let mut pro = String::new();
            for (pn, pt) in params {
                let local = local_of(pn);
                let id = format!("p_{}", rust_ident(&local));
                let _ = write!(sig, ", {id}: {}", param_ty(*pt));
                let access = match pt {
                    Ty::Num | Ty::Bool | Ty::Node => id.clone(),
                    _ => {
                        let _ = writeln!(pro, "    let {id} = &{id};");
                        format!("{id}.clone()")
                    }
                };
                env.vars.insert(local, Var::new(access, *pt));
            }
            cg.in_function = true;
            let mut rty = *ret;
            let body = fn_body(&mut cg, &parse, &f.body, &env, &mut rty, &schema.namespaces);
            cg.in_function = false;
            match body {
                Ok(b) => {
                    let rty = rty.unwrap_or(Ty::Bool);
                    let _ = writeln!(
                        fns_xsl,
                        "/// xsl:function {}\n#[allow(unreachable_code)]\nfn {rust_name}<'a, 'i: 'a>({sig}) -> {} {{\n    let nc = &ix.codes[..];\n{pro}{b}}}\n",
                        f.name,
                        ret_ty(rty)
                    );
                    if let Some(s) = cg.funcs.values_mut().find(|s| s.rust_name == *rust_name) {
                        s.ret = rty;
                    }
                }
                Err(e) => newly.push((rust_name.clone(), f.name.clone(), e)),
            }
        }
        if newly.is_empty() {
            break;
        }
        for (rust_name, name, e) in newly {
            warnings.push(format!("[{module}] xsl:function {name} non traduisible ({e}) -> à écrire dans src/ext_hooks.rs"));
            if let Some(s) = cg.funcs.values_mut().find(|s| s.rust_name == rust_name) {
                s.hook = true;
                s.rust_name = hook_path(&rust_name);
            }
            hooked.push(rust_name);
        }
    }
    for (f, rust_name, params, _) in &fn_defs {
        if !hooked.contains(rust_name) {
            continue;
        }
        let Some(sig) = cg.funcs.values().find(|s| s.rust_name == hook_path(rust_name)).cloned() else { continue };
        let args: Vec<String> =
            params.iter().map(|(n, t)| format!("{}: {}", rust_ident(&local_of(n)), param_ty(*t))).collect();
        hooks.push((
            format!(
                "pub fn {}<'a, 'i: 'a>(ix: &'a DocIndex, {}) -> {}",
                rust_name.replacen("fn_", "ext_", 1),
                args.join(", "),
                ret_ty(sig.ret)
            ),
            format!("xsl:function {}", f.name),
        ));
    }
    let mut skipped = 0usize;

    let mut compile_global = |scope: &str,
                              l: &crate::schematron::Let,
                              env_init: &mut Env,
                              env_rules: &mut Env,
                              cg: &mut Gen,
                              warnings: &mut Vec<String>,
                              unsupported: &mut Vec<Unsupported>| {
        let key = local_of(&l.name);
        let field = format!("{}{}", scope, rust_ident(&key));
        let Some(value) = &l.value else {
            warnings.push(format!("[{module}] let ${} sans attribut value : ignoré", l.name));
            return;
        };
        let res = parser
            .parse_xpath(value)
            .map_err(|e| format!("erreur de parsing XPath : {e:?}"))
            .and_then(|x| cg.xpath(&x, env_init).map(|c| (c, xpath::literal_string(&x))));
        let (code, konst) = match res {
            Ok(v) => v,
            Err(e) => {
                warnings.push(format!("[{module}] let ${} non transpilé ({e}) : {value}", l.name));
                unsupported.push(Unsupported { id: format!("${}", l.name), what: "let", expr: value.clone(), reason: e });
                env_init.vars.remove(&key);
                env_rules.vars.remove(&key);
                return;
            }
        };
        if code.foreign {
            warnings.push(format!("[{module}] let ${} : nœuds d'un document externe non supportés", l.name));
            return;
        }
        let (ty_rust, bind, acc_init, acc_rule, init) = match code.ty {
            Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => {
                let (elem, adapt) = match code.ty {
                    Ty::Nodes => ("Node<'a, 'i>", "copied"),
                    Ty::Attrs => ("&'a str", "copied"),
                    Ty::StrSeq => ("Cow<'a, str>", "cloned"),
                    _ => ("Option<Decimal>", "copied"),
                };
                (
                    format!("Vec<{elem}>"),
                    format!("let {field}_val: Vec<{elem}> = ({}).collect(); let {field} = &{field}_val;", code.code),
                    format!("{field}.iter().{adapt}()"),
                    format!("g.{field}.iter().{adapt}()"),
                    format!("{field}: {field}_val,"),
                )
            }
            Ty::Str => (
                "Cow<'a, str>".to_string(),
                format!("let {field}_val: Cow<'a, str> = {}; let {field} = &{field}_val;", code.code),
                format!("{field}.clone()"),
                format!("g.{field}.clone()"),
                format!("{field}: {field}_val,"),
            ),
            Ty::Num | Ty::Bool | Ty::Node => (
                match code.ty {
                    Ty::Num => "Option<Decimal>",
                    Ty::Bool => "bool",
                    _ => "Node<'a, 'i>",
                }
                .to_string(),
                format!("let {field} = {};", code.code),
                field.clone(),
                format!("g.{field}"),
                format!("{field},"),
            ),
            Ty::Empty => {
                let v = Var::new("()", Ty::Empty);
                env_init.vars.insert(key.clone(), v.clone());
                env_rules.vars.insert(key, v);
                return;
            }
        };
        let _ = writeln!(g_fields, "    pub {field}: {ty_rust},");
        let _ = writeln!(g_body, "    // ${} := {}\n    {bind}", l.name, value.replace('\n', " "));
        let _ = writeln!(g_init, "        {init}");
        env_init.vars.insert(key.clone(), Var { access: acc_init, ty: code.ty, const_str: konst.clone(), foreign: false });
        env_rules.vars.insert(key, Var { access: acc_rule, ty: code.ty, const_str: konst, foreign: false });
    };

    for l in &schema.lets {
        compile_global("g_", l, &mut global_env_init, &mut global_env_rules, &mut cg, &mut warnings, &mut unsupported);
    }
    // Comme dans l'implémentation XSLT de référence, les <let> de pattern sont des
    // variables globales, visibles depuis tous les patterns.
    for (pi, p) in schema.patterns.iter().enumerate() {
        for l in &p.lets {
            compile_global(&format!("p{pi}_"), l, &mut global_env_init, &mut global_env_rules, &mut cg, &mut warnings, &mut unsupported);
        }
    }
    for _ in &schema.patterns {
        pattern_envs.push((global_env_init.clone(), global_env_rules.clone()));
    }

    // ---------------------------------------------------------------- rules
    let mut total = 0;
    let mut compiled = 0;
    let mut fns = String::new();
    // Les règles sont réparties dans des sous-modules : rustc découpe ses unités de
    // compilation par module, ce qui parallélise fortement le build release.
    const CHUNK: usize = 24;
    let mut chunks: Vec<String> = vec![];
    // pattern -> liste ordonnée de (clés locales, index de règle)
    let mut dispatch: Vec<Vec<(Vec<Option<u16>>, usize)>> = vec![];
    let mut rule_idx = 0usize;
    // ri -> (appel du matcher, appel de la règle) quand elles sont partagées
    let mut shared_calls: std::collections::HashMap<usize, (Option<String>, Option<String>)> = Default::default();

    for (pi, p) in schema.patterns.iter().enumerate() {
        let mut entries = vec![];
        let penv = &pattern_envs[pi].1;
        // Les chemins absolus des règles de ce pattern sont calculés une fois par document.
        cg.hoist_env = Some(penv.with_ctx("g.root", Ty::Node));
        for rule in &p.rules {
            rule_idx += 1;
            let ri = rule_idx;
            let ids: Vec<&str> = rule.checks.iter().map(|c| c.id.as_str()).collect();
            total += rule.checks.len();

            // Matcher de contexte
            let matcher = parser
                .parse_xpath(&rule.context)
                .map_err(|e| format!("erreur de parsing XPath : {e:?}"))
                .and_then(|x| context_matcher(&x, &mut cg, penv));
            let (keys, mcode) = match matcher {
                Ok(m) => m,
                Err(e) => {
                    warnings.push(format!("[{module}] contexte non transpilé ({e}) : {} — règles {ids:?} ignorées", rule.context));
                    let _ = writeln!(fns, "// TODO: fallback pour la règle de contexte {:?} ({e})", rule.context);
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
                let key = local_of(&l.name);
                let name = format!("v_{}", rust_ident(&key));
                let res = parser
                    .parse_xpath(value)
                    .map_err(|e| format!("erreur de parsing XPath : {e:?}"))
                    .and_then(|x| cg.xpath(&x, &env).map(|c| (c, xpath::literal_string(&x))));
                match res {
                    Ok((code, konst)) => {
                        let (bind, access) = bind_local(&name, &code);
                        let _ = writeln!(body, "    // ${} := {}\n    {bind}", l.name, value.replace('\n', " "));
                        env.vars.insert(key, Var { access, ty: code.ty, const_str: konst, foreign: code.foreign });
                    }
                    Err(e) => {
                        warnings.push(format!("[{module}] let ${} non transpilé ({e}) : {value}", l.name));
                        env.vars.remove(&key);
                    }
                }
            }
            for chk in &rule.checks {
                let res = parser
                    .parse_xpath(&chk.test)
                    .map_err(|e| format!("erreur de parsing XPath : {e:?}"))
                    .and_then(|x| cg.xpath(&x, &env))
                    .and_then(|x| cg.coerce(x, ExpectedType::Bool));
                match res {
                    Ok(t) => {
                        compiled += 1;
                        let cond = if chk.kind == CheckKind::Assert { format!("!({})", t.code) } else { t.code };
                        let _ = writeln!(
                            body,
                            "    // [{}] {}\n    if {cond} {{\n        out.push(ValidationError::new({:?}, {:?}, {:?}, c0));\n    }}",
                            chk.id,
                            chk.test.replace('\n', " "),
                            chk.id,
                            chk.flag,
                            chk.message
                        );
                    }
                    Err(e) if !opts.skip_unsupported => {
                        // hook : ext_rule_<ID>_r<n>(ix, nœud de contexte) renvoie la valeur du test
                        let hook = format!("ext_rule_{}_r{ri}", rust_ident(&chk.id));
                        warnings.push(format!(
                            "[{module}] {} non traduisible ({e}) -> {hook} à écrire dans src/ext_hooks.rs : {}",
                            chk.id, chk.test
                        ));
                        let call = format!("crate::ext_hooks::{module}::{hook}(ix, c0)");
                        let cond = if chk.kind == CheckKind::Assert { format!("!{call}") } else { call };
                        let _ = writeln!(
                            body,
                            "    // [{}] implémentation manuelle ({e})\n    if {cond} {{\n        out.push(ValidationError::new({:?}, {:?}, {:?}, c0));\n    }}",
                            chk.id, chk.id, chk.flag, chk.message
                        );
                        hooks.push((
                            format!("pub fn {hook}<'a, 'i: 'a>(ix: &'a DocIndex, ctx: Node<'a, 'i>) -> bool"),
                            format!(
                                "[{}] contexte `{}` — test : {}",
                                chk.id,
                                rule.context.split_whitespace().collect::<Vec<_>>().join(" "),
                                chk.test.split_whitespace().collect::<Vec<_>>().join(" ")
                            ),
                        ));
                    }
                    Err(e) => {
                        skipped += 1;
                        warnings.push(format!("[{module}] {} IGNORÉE ({e}) : {}", chk.id, chk.test));
                        let _ = writeln!(body, "    // TODO: règle {} ignorée ({e})\n    //   test = {}", chk.id, chk.test.replace('\n', " "));
                        unsupported.push(Unsupported { id: chk.id.clone(), what: "assert", expr: chk.test.clone(), reason: e });
                    }
                }
            }

            let chunk = (ri - 1) / CHUNK;
            if chunks.len() <= chunk {
                chunks.resize(chunk + 1, String::new());
            }
            let fns = &mut chunks[chunk];
            let ctx_doc = rule.context.replace('\n', " ");
            let m_body = format!("    let ix = g.index; let nc = &ix.codes[..];\n    {mcode}\n");
            let r_body = format!("    let ix = g.index; let nc = &ix.codes[..];\n{body}");
            let m_shared = shared.register('m', &ctx_doc, &m_body);
            let r_shared = shared.register('r', "", &r_body);
            if m_shared.is_none() {
                let _ = writeln!(
                    fns,
                    "/// contexte : {ctx_doc}\n#[inline]\npub(super) fn m{ri}<'a, 'i: 'a>(node: Node<'a, 'i>, g: &Globals<'a, 'i>) -> bool {{\n{m_body}}}\n"
                );
            }
            if r_shared.is_none() {
                let _ = writeln!(
                    fns,
                    "#[inline(never)]\npub(super) fn r{ri}<'a, 'i: 'a>(c0: Node<'a, 'i>, g: &Globals<'a, 'i>, out: &mut Vec<ValidationError>) {{\n{r_body}}}\n"
                );
            }
            shared_calls.insert(ri, (m_shared, r_shared));
            entries.push((keys, ri));
        }
        dispatch.push(entries);
    }

    cg.hoist_env = None;
    let mut h_fields = String::new();
    let mut h_init = String::new();
    let mut h_fns = String::new();
    for (f, ty, code) in &cg.hoisted {
        let (t, mat) = match ty {
            Ty::Nodes => ("Vec<Node<'a, 'i>>".to_string(), format!("({code}).collect()")),
            Ty::Attrs => ("Vec<&'a str>".to_string(), format!("({code}).collect()")),
            Ty::StrSeq => ("Vec<Cow<'a, str>>".to_string(), format!("({code}).collect()")),
            Ty::NumSeq => ("Vec<Option<Decimal>>".to_string(), format!("({code}).collect()")),
            Ty::Str => ("Cow<'a, str>".to_string(), code.clone()),
            Ty::Num => ("Option<Decimal>".to_string(), code.clone()),
            Ty::Bool => ("bool".to_string(), code.clone()),
            _ => unreachable!(),
        };
        let _ = writeln!(h_fields, "    {f}: std::cell::OnceCell<{t}>,");
        let _ = writeln!(h_init, "        {f}: std::cell::OnceCell::new(),");
        let _ = writeln!(h_fns, "#[inline(never)]\nfn hoist_{f}<'a, 'i: 'a>(g: &Globals<'a, 'i>) -> {t} {{\n    let ix = g.index; let nc = &ix.codes[..];\n    {mat}\n}}\n");
    }

    // ------------------------------------------------------------ dispatch
    let mut disp = String::new();
    for (pi, entries) in dispatch.iter().enumerate() {
        if entries.is_empty() {
            continue;
        }
        // Pour chaque nom local : règles candidates dans l'ordre du pattern
        // (une règle « wildcard » est candidate pour tous les noms).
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
                .map(|ri| {
                    let k = (ri - 1) / CHUNK;
                    let (m, r) = &shared_calls[ri];
                    let m = m.as_ref().map_or(format!("c{k}::m{ri}(n, g)"), |p| format!("{p}(n, &g.base)"));
                    let r = r.as_ref().map_or(format!("c{k}::r{ri}(n, g, out)"), |p| format!("{p}(n, &g.base, out)"));
                    format!("if {m} {{ {r} }}")
                })
                .collect::<Vec<_>>()
                .join(" else ")
        };
        let _ = writeln!(disp, "    // pattern {:?}\n    match code {{", schema.patterns[pi].id);
        for (name, list) in &names {
            let _ = writeln!(disp, "        {name} => {{ {} }}", chain(list));
        }
        if wildcard.is_empty() {
            let _ = writeln!(disp, "        _ => {{}}");
        } else {
            let _ = writeln!(disp, "        _ => {{ {} }}", chain(&wildcard));
        }
        let _ = writeln!(disp, "    }}");
    }

    // -------------------------------------------------------------- module
    let _ = writeln!(out, "#[allow(unused, non_snake_case, clippy::all)]\npub mod {module} {{");
    out.push_str(
        "use std::borrow::Cow;\nuse std::sync::OnceLock;\nuse regex::Regex;\nuse roxmltree::Node;\nuse rust_decimal::Decimal;\nuse crate::runtime as rt;\nuse crate::runtime::ValidationError;\n\n",
    );
    for (name, path) in &cg.docs {
        let f = name.to_lowercase();
        let _ = writeln!(
            out,
            "/// document externe embarqué à la compilation : {path}\nstatic {name}_SRC: &str = include_str!({path:?});\nfn {f}() -> &'static roxmltree::Document<'static> {{\n    static D: OnceLock<roxmltree::Document<'static>> = OnceLock::new();\n    D.get_or_init(|| roxmltree::Document::parse({name}_SRC).expect(\"document externe invalide\"))\n}}"
        );
    }
    for (name, _) in &cg.regexes {
        let _ = writeln!(out, "static {name}: OnceLock<Regex> = OnceLock::new();");
    }
    let _ = writeln!(out, "\npub const ASSERTS_TOTAL: usize = {total};\npub const ASSERTS_COMPILED: usize = {compiled};");
    let _ = writeln!(out, "pub static UNSUPPORTED: &[rt::Unsupported] = &[");
    for u in &unsupported {
        let _ = writeln!(
            out,
            "    rt::Unsupported {{ id: {:?}, what: {:?}, expr: {:?}, reason: {:?} }},",
            u.id, u.what, u.expr, u.reason
        );
    }
    let _ = writeln!(out, "];\n");
    let _ = writeln!(
        out,
        "pub struct Globals<'a, 'i: 'a> {{\n    pub root: Node<'a, 'i>,\n    pub index: &'a rt::DocIndex,\n    /// vue minimale du document, passée aux fonctions partagées entre modules\n    pub base: rt::Base<'a, 'i>,\n{g_fields}{h_fields}    _p: std::marker::PhantomData<&'a ()>,\n}}\n"
    );
    let _ = writeln!(
        out,
        "fn globals<'a, 'i: 'a>(c0: Node<'a, 'i>, ix: &'a rt::DocIndex) -> Globals<'a, 'i> {{\n    let nc = &ix.codes[..];\n{g_body}    Globals {{\n        root: c0,\n        index: ix,\n        base: rt::Base {{ root: c0, index: ix }},\n{g_init}{h_init}        _p: std::marker::PhantomData,\n    }}\n}}\n"
    );
    out.push_str(&fns_xsl);
    out.push_str(&fns);
    out.push_str(&h_fns);
    for (k, body) in chunks.iter().enumerate() {
        let _ = writeln!(out, "mod c{k} {{\nuse super::*;\n{body}}}\n");
    }
    let _ = writeln!(
        out,
        "#[inline]\nfn dispatch<'a, 'i: 'a>(n: Node<'a, 'i>, g: &Globals<'a, 'i>, out: &mut Vec<ValidationError>) {{\n    let code = g.index.codes[n.id().get() as usize];\n{disp}}}\n"
    );
    out.push_str(
        "/// Valide un document en une seule passe sur `descendants()`.\n\
pub fn validate(doc: &roxmltree::Document) -> Vec<ValidationError> {\n\
    let root = doc.root();\n\
    let index = rt::DocIndex::new(doc, super::name_code);\n\
    let g = globals(root, &index);\n\
    let mut out = Vec::new();\n\
    for n in root.descendants() {\n\
        if n.is_element() {\n\
            dispatch(n, &g, &mut out);\n\
        }\n\
    }\n\
    out\n\
}\n",
    );
    out.push_str("}\n\n");

    Compiled { code: out, warnings, total, compiled, hooks, skipped }
}

// ---------------------------------------------------------------------------
// Matchers de contexte (motifs XSLT)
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
                ast::NodeTest::NameTest(ast::NameTest::Name(n)) => {
                    Some(xpath::name_code(n.value.namespace(), n.value.local_name()))
                }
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

/// Code booléen : `cur` correspond-il au motif `steps` (dont la dernière étape le désigne) ?
fn match_steps(steps: &[ast::StepExprS], cur: &str, cg: &mut Gen, env: &Env) -> Result<String, String> {
    let Some((last, rest)) = steps.split_last() else { return Ok("true".into()) };
    if is_root_step(&last.value) {
        return if rest.is_empty() { Ok(format!("rt::is_doc({cur})")) } else { Err("motif invalide".into()) };
    }
    let ast::StepExpr::AxisStep(ax) = &last.value else {
        return Err("étape de motif non supportée".into());
    };
    if ax.axis != ast::Axis::Child {
        return Err(format!("axe {:?} dans un motif", ax.axis));
    }
    let mut conds = vec![match xpath::node_filter(&ax.node_test)? {
        xpath::Filter::Any | xpath::Filter::Text => return Err("test de nœud non supporté dans un motif".into()),
        f => f.cond(cur),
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
            // A//B : un ancêtre de B correspond à A
            if !(rest2.is_empty() || (rest2.len() == 1 && is_root_step(&rest2[0].value))) {
                let a = cg.fresh("a");
                let inner = match_steps(rest2, &a, cg, env)?;
                conds.push(format!("{cur}.ancestors().skip(1).any(|{a}| {inner})"));
            }
        } else {
            let p = cg.fresh("p");
            let inner = match_steps(rest, &p, cg, env)?;
            conds.push(format!("{cur}.parent().is_some_and(|{p}| {inner})"));
        }
    }
    Ok(format!("({})", conds.join(" && ")))
}
