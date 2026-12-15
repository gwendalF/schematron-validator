//! Transpileur AST XPath (`xee-xpath-ast`) -> expressions Go.
//!
//! Même stratégie que le backend Rust (build/xpath.rs) : chaque sous-expression
//! a un type statique et produit une expression Go de ce type.
//!
//! | Ty     | Type Go               |
//! |--------|-----------------------|
//! | Node   | `rt.Node`             |
//! | Nodes  | `iter.Seq[rt.Node]`   |
//! | Attrs  | `iter.Seq[string]`    |
//! | Str    | `string`              |
//! | Num    | `rt.Dec`              |
//! | Bool   | `bool`                |
//! | StrSeq | `iter.Seq[string]`    |
//! | NumSeq | `iter.Seq[rt.Dec]`    |
//!
//! Les `iter.Seq` Go sont ré-itérables : une variable de type séquence peut
//! être utilisée plusieurs fois sans copie.
//!
//! Variables Go toujours en portée dans le code généré : `d` (*rt.Doc),
//! `ix` (*rt.Index), `g` (*globals).

use std::collections::HashMap;
use std::path::PathBuf;

use xee_xpath_ast::ast;
use xee_xpath_ast::{FN_NAMESPACE, XS_NAMESPACE};
use xot::xmlname::NameStrInfo;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Ty {
    Node,
    Nodes,
    Attrs,
    Str,
    Num,
    Bool,
    StrSeq,
    NumSeq,
    Empty,
}

impl Ty {
    pub fn is_single(self) -> bool {
        matches!(self, Ty::Node | Ty::Str | Ty::Num | Ty::Bool)
    }
}

/// Type Go d'une valeur.
pub fn go_ty(t: Ty) -> &'static str {
    match t {
        Ty::Node => "rt.Node",
        Ty::Nodes => "iter.Seq[rt.Node]",
        Ty::Attrs | Ty::StrSeq => "iter.Seq[string]",
        Ty::Str => "string",
        Ty::Num => "rt.Dec",
        Ty::Bool => "bool",
        Ty::NumSeq => "iter.Seq[rt.Dec]",
        Ty::Empty => "iter.Seq[rt.Node]",
    }
}

/// Type Go des items d'une séquence.
fn item_ty(t: Ty) -> &'static str {
    match t {
        Ty::Nodes | Ty::Node | Ty::Empty => "rt.Node",
        Ty::NumSeq | Ty::Num => "rt.Dec",
        _ => "string",
    }
}

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[allow(dead_code)]
pub enum ExpectedType {
    Node,
    NodeList,
    Decimal,
    String,
    Bool,
    Any,
}

#[derive(Clone, Debug)]
pub struct Code {
    pub ty: Ty,
    pub code: String,
    /// Document (expression Go) auquel appartiennent les nœuds de cette valeur.
    pub dv: String,
}

fn c(ty: Ty, code: impl Into<String>) -> Code {
    Code { ty, code: code.into(), dv: "d".into() }
}

fn cd(ty: Ty, code: impl Into<String>, dv: &str) -> Code {
    Code { ty, code: code.into(), dv: dv.to_string() }
}

#[derive(Clone, Debug)]
pub struct Var {
    pub access: String,
    pub ty: Ty,
    pub const_str: Option<String>,
    pub dv: String,
}

impl Var {
    pub fn new(access: impl Into<String>, ty: Ty) -> Var {
        Var { access: access.into(), ty, const_str: None, dv: "d".into() }
    }
}

#[derive(Clone, Debug, Default)]
pub struct Env {
    /// élément de contexte : (expression Go, type, document)
    pub ctx: Option<(String, Ty, String)>,
    pub vars: HashMap<String, Var>,
}

impl Env {
    pub fn with_ctx(&self, code: impl Into<String>, ty: Ty) -> Env {
        self.with_ctx_doc(code, ty, "d")
    }
    pub fn with_ctx_doc(&self, code: impl Into<String>, ty: Ty, dv: &str) -> Env {
        let mut e = self.clone();
        e.ctx = Some((code.into(), ty, dv.to_string()));
        e
    }
}

pub type R = Result<Code, String>;

/// Fonctions `u:*` Peppol implémentées à la main dans schrt/ext.go (prioritaires
/// sur la transpilation de la xsl:function correspondante).
const NATIVE: &[(&str, &str, &[ExpectedType], Ty)] = &[
    ("gln", "rt.ExtGLN", &[ExpectedType::String], Ty::Bool),
    ("slack", "rt.ExtSlack", &[ExpectedType::Decimal, ExpectedType::Decimal, ExpectedType::Decimal], Ty::Bool),
    ("mod11", "rt.ExtMod11", &[ExpectedType::String], Ty::Bool),
    ("mod97-0208", "rt.ExtMod97BE", &[ExpectedType::String], Ty::Bool),
    ("abn", "rt.ExtABN", &[ExpectedType::String], Ty::Bool),
    ("TinVerification", "rt.ExtTinVerification", &[ExpectedType::String], Ty::Bool),
    ("checkSEOrgnr", "rt.ExtCheckSEOrgnr", &[ExpectedType::String], Ty::Bool),
    ("mod89-LU_VAT", "rt.ExtMod89LU", &[ExpectedType::String], Ty::Bool),
];

/// Signature d'une xsl:function transpilée.
#[derive(Clone, Debug)]
pub struct FnSig {
    pub go_name: String,
    pub params: Vec<Ty>,
    pub ret: Ty,
    /// implémentée à la main (`ext_*`, signature `func(d *rt.Doc, args...) ret`)
    pub hook: bool,
}

pub struct Gen {
    counter: usize,
    pub regexes: Vec<(String, String)>,
    pub hoist_env: Option<Env>,
    pub hoisted: Vec<(String, Ty, String)>,
    /// noms qualifiés -> code entier (index + 1)
    pub names: Vec<(String, String)>,
    /// xsl:function connues : (namespace, local) -> signature
    pub funcs: HashMap<(String, String), FnSig>,
    /// documents externes (`document('x.xml')`) : (variable Go, chemin, contenu)
    pub docs: Vec<(String, String, String)>,
    pub base_dir: PathBuf,
    /// vrai pendant la génération d'une xsl:function (pas de hoisting : `g` peut
    /// ne pas être encore initialisé quand la fonction sert à un let global)
    pub in_function: bool,
}

pub fn go_str(s: &str) -> String {
    let mut out = String::from("\"");
    for ch in s.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if (c as u32) < 0x20 || c == '\u{7f}' => out.push_str(&format!("\\x{:02x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

pub fn go_ident(s: &str) -> String {
    s.chars().map(|c| if c.is_ascii_alphanumeric() { c } else { '_' }).collect()
}

impl Gen {
    pub fn new(base_dir: PathBuf) -> Self {
        Gen {
            counter: 0,
            regexes: vec![],
            hoist_env: None,
            hoisted: vec![],
            names: vec![],
            funcs: HashMap::new(),
            docs: vec![],
            base_dir,
            in_function: false,
        }
    }

    pub fn fresh(&mut self, p: &str) -> String {
        self.counter += 1;
        format!("{p}{}", self.counter)
    }

    pub fn name_code(&mut self, ns: &str, local: &str) -> u16 {
        let pos = self.names.iter().position(|(a, b)| a == ns && b == local).unwrap_or_else(|| {
            self.names.push((ns.to_string(), local.to_string()));
            self.names.len() - 1
        });
        (pos + 1) as u16
    }

    // -------------------------------------------------------------- tests de nœud

    /// Condition Go « le nœud `n` (du document `dv`) satisfait le test ».
    pub fn filter_cond(&mut self, f: &Filter, n: &str, dv: &str) -> String {
        match f {
            Filter::Any => "true".into(),
            Filter::Element => format!("{dv}.IsElem({n})"),
            Filter::Text => format!("{dv}.IsText({n})"),
            Filter::Name(ns, l) if dv == "d" => format!("(ix.Code({n}) == {})", self.name_code(ns, l)),
            Filter::Name(ns, l) => format!("{dv}.IsName({n}, {}, {})", go_str(ns), go_str(l)),
            Filter::Ns(ns) => format!("({dv}.IsElem({n}) && {dv}.NS({n}) == {})", go_str(ns)),
            Filter::Local(l) => format!("({dv}.IsElem({n}) && {dv}.Local({n}) == {})", go_str(l)),
        }
    }

    // -------------------------------------------------------------- conversions

    pub fn coerce(&mut self, x: Code, to: ExpectedType) -> R {
        let dv = x.dv.clone();
        Ok(match to {
            ExpectedType::Any => x,
            ExpectedType::Bool => c(Ty::Bool, to_bool(&x)),
            ExpectedType::String => c(Ty::Str, to_str(&x)),
            ExpectedType::Decimal => c(Ty::Num, to_num(&x)),
            ExpectedType::NodeList => cd(Ty::Nodes, to_nodes(&x)?, &dv),
            ExpectedType::Node => match x.ty {
                Ty::Node => x,
                _ => return Err(format!("nœud unique attendu, trouvé {:?}", x.ty)),
            },
        })
    }

    pub fn gen_as(&mut self, e: &ast::ExprSingle, env: &Env, to: ExpectedType) -> R {
        let x = self.single(e, env)?;
        self.coerce(x, to)
    }

    pub fn coerce_ty(&mut self, x: Code, t: Ty) -> R {
        if x.ty == t {
            return Ok(x);
        }
        Ok(match t {
            Ty::Bool => c(t, to_bool(&x)),
            Ty::Str => c(t, to_str(&x)),
            Ty::Num => c(t, to_num(&x)),
            Ty::Nodes => cd(t, to_nodes(&x)?, &x.dv),
            Ty::StrSeq => c(t, to_str_iter(&x)),
            Ty::NumSeq => c(t, to_num_iter(&x)),
            Ty::Node => return Err("nœud unique attendu".into()),
            _ => return Err(format!("conversion vers {t:?} impossible")),
        })
    }

    // -------------------------------------------------------------- expressions

    pub fn xpath(&mut self, x: &ast::XPath, env: &Env) -> R {
        self.expr(&x.0.value, env)
    }

    pub fn single_expr(&mut self, e: &ast::Expr, env: &Env) -> R {
        self.expr(e, env)
    }

    fn expr(&mut self, e: &ast::Expr, env: &Env) -> R {
        if e.0.len() == 1 {
            return self.single(&e.0[0].value, env);
        }
        let mut parts = vec![];
        for s in &e.0 {
            parts.push(self.single(&s.value, env)?);
        }
        sequence(parts)
    }

    fn expr_or_empty(&mut self, e: &ast::ExprOrEmpty, env: &Env) -> R {
        match e {
            None => Ok(c(Ty::Empty, "")),
            Some(e) => self.expr(e, env),
        }
    }

    pub fn single(&mut self, e: &ast::ExprSingle, env: &Env) -> R {
        match e {
            ast::ExprSingle::Path(p) => self.path(p, env),
            ast::ExprSingle::Apply(a) => self.apply(a, env),
            ast::ExprSingle::Binary(b) => self.binary(b, env),
            ast::ExprSingle::If(i) => self.if_(i, env),
            ast::ExprSingle::Quantified(q) => self.quantified(q, env),
            ast::ExprSingle::For(f) => self.for_(f, env),
            ast::ExprSingle::Let(l) => self.let_(l, env),
        }
    }

    fn apply(&mut self, a: &ast::ApplyExpr, env: &Env) -> R {
        let x = self.path(&a.path_expr, env)?;
        match &a.operator {
            ast::ApplyOperator::Unary(ops) => {
                let mut code = to_num(&x);
                for op in ops {
                    if *op == ast::UnaryOperator::Minus {
                        code = format!("rt.Neg({code})");
                    }
                }
                Ok(c(Ty::Num, code))
            }
            ast::ApplyOperator::Castable(t) => {
                let s = to_str(&x);
                let f = match t.name.value.local_name() {
                    "integer" => "rt.CastableInt",
                    "decimal" | "double" | "float" => "rt.CastableDec",
                    "date" => "rt.IsDate",
                    "string" => return Ok(c(Ty::Bool, "true")),
                    other => return Err(format!("castable as xs:{other} non supporté")),
                };
                Ok(c(Ty::Bool, format!("{f}({s})")))
            }
            ast::ApplyOperator::Cast(t) => self.xs_cast(t.name.value.local_name(), x),
            ast::ApplyOperator::SimpleMap(paths) => {
                let mut cur = x;
                for p in paths {
                    cur = self.map_over(cur, env, |g, env| g.path(p, env))?;
                }
                Ok(cur)
            }
            _ => Err("treat as / instance of non supportés".into()),
        }
    }

    fn xs_cast(&mut self, ty: &str, x: Code) -> R {
        if matches!(ty, "date" | "string") && matches!(x.ty, Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::Empty) {
            let it = to_str_iter(&x);
            return Ok(if ty == "date" { c(Ty::StrSeq, format!("rt.Map({it}, rt.ToDate)")) } else { c(Ty::StrSeq, it) });
        }
        Ok(match ty {
            "decimal" | "double" | "float" | "numeric" => c(Ty::Num, to_num(&x)),
            "integer" | "int" | "long" | "short" | "nonNegativeInteger" | "positiveInteger" => match x.ty {
                Ty::Num | Ty::NumSeq => c(Ty::Num, format!("rt.Trunc({})", to_num(&x))),
                _ => c(Ty::Num, format!("rt.ParseInt({})", to_str(&x))),
            },
            "string" | "normalizedString" | "token" | "anyURI" | "untypedAtomic" => c(Ty::Str, to_str(&x)),
            "date" => c(Ty::Str, format!("rt.ToDate({})", to_str(&x))),
            "boolean" => match x.ty {
                Ty::Bool => x,
                Ty::Num => c(Ty::Bool, to_bool(&x)),
                _ => c(Ty::Bool, format!("(rt.UntypedBool({}) == rt.BoolTrue)", to_str(&x))),
            },
            other => return Err(format!("cast vers xs:{other} non supporté")),
        })
    }

    fn binary(&mut self, b: &ast::BinaryExpr, env: &Env) -> R {
        use ast::BinaryOperator as B;
        let l = self.path(&b.left, env)?;
        let r = self.path(&b.right, env)?;
        Ok(match b.operator {
            B::And => c(Ty::Bool, format!("({} && {})", to_bool(&l), to_bool(&r))),
            B::Or => c(Ty::Bool, format!("({} || {})", to_bool(&l), to_bool(&r))),
            B::GenEq | B::ValueEq => compare(&l, &r, "Eq")?,
            B::GenNe | B::ValueNe => compare(&l, &r, "Ne")?,
            B::GenLt | B::ValueLt => compare(&l, &r, "Lt")?,
            B::GenLe | B::ValueLe => compare(&l, &r, "Le")?,
            B::GenGt | B::ValueGt => compare(&l, &r, "Gt")?,
            B::GenGe | B::ValueGe => compare(&l, &r, "Ge")?,
            B::Add => c(Ty::Num, format!("rt.Add({}, {})", to_num(&l), to_num(&r))),
            B::Sub => c(Ty::Num, format!("rt.Sub({}, {})", to_num(&l), to_num(&r))),
            B::Mul => c(Ty::Num, format!("rt.Mul({}, {})", to_num(&l), to_num(&r))),
            B::Div => c(Ty::Num, format!("rt.Div({}, {})", to_num(&l), to_num(&r))),
            B::IntDiv => c(Ty::Num, format!("rt.IDiv({}, {})", to_num(&l), to_num(&r))),
            B::Mod => c(Ty::Num, format!("rt.Mod({}, {})", to_num(&l), to_num(&r))),
            B::Concat => c(Ty::Str, format!("({} + {})", to_str(&l), to_str(&r))),
            B::Range => c(Ty::NumSeq, format!("rt.Range({}, {})", to_num(&l), to_num(&r))),
            B::Union => cd(Ty::Nodes, format!("rt.Chain({}, {})", to_nodes(&l)?, to_nodes(&r)?), &l.dv),
            other => return Err(format!("opérateur {other:?} non supporté")),
        })
    }

    fn if_(&mut self, i: &ast::IfExpr, env: &Env) -> R {
        let cond = self.expr(&i.condition.value, env)?;
        let a = self.single(&i.then.value, env)?;
        let b = self.single(&i.else_.value, env)?;
        let cond = to_bool(&cond);
        let (a, b) = unify(a, b)?;
        if a.ty.is_single() {
            Ok(cd(
                a.ty,
                format!("func() {} {{ if {cond} {{ return {} }}; return {} }}()", go_ty(a.ty), a.code, b.code),
                &a.dv,
            ))
        } else {
            Ok(cd(a.ty, format!("rt.IfSeq({cond}, {}, {})", a.code, b.code), &a.dv))
        }
    }

    /// Variable d'itération (`some`, `every`, `for`) : (param, séquence, env, type de l'item).
    fn bind_item(&mut self, seq: &Code, name: &str, env: &Env) -> Result<(String, String, Env, Ty), String> {
        let p = self.fresh("v");
        let (item, iter) = match seq.ty {
            Ty::Node | Ty::Nodes | Ty::Empty => (Ty::Node, to_nodes(seq)?),
            Ty::Attrs | Ty::Str | Ty::StrSeq => (Ty::Str, to_str_iter(seq)),
            Ty::Num | Ty::NumSeq => (Ty::Num, to_num_iter(seq)),
            Ty::Bool => return Err("itération sur un booléen".into()),
        };
        let mut env = env.clone();
        env.vars.insert(name.to_string(), Var { access: p.clone(), ty: item, const_str: None, dv: seq.dv.clone() });
        Ok((p, iter, env, item))
    }

    fn quantified(&mut self, q: &ast::QuantifiedExpr, env: &Env) -> R {
        let seq = self.single(&q.var_expr.value, env)?;
        let (p, iter, env2, item) = self.bind_item(&seq, q.var_name.value.local_name(), env)?;
        let body = self.gen_as(&q.satisfies_expr.value, &env2, ExpectedType::Bool)?;
        let f = if q.quantifier == ast::Quantifier::Some { "rt.Any" } else { "rt.All" };
        Ok(c(Ty::Bool, format!("{f}({iter}, func({p} {}) bool {{ return {} }})", go_ty(item), body.code)))
    }

    fn for_(&mut self, f: &ast::ForExpr, env: &Env) -> R {
        let seq = self.single(&f.var_expr.value, env)?;
        let (p, iter, env2, item) = self.bind_item(&seq, f.var_name.value.local_name(), env)?;
        let body = self.single(&f.return_expr.value, &env2)?;
        map_result(&iter, &p, item, body, false)
    }

    fn let_(&mut self, l: &ast::LetExpr, env: &Env) -> R {
        let v = self.single(&l.var_expr.value, env)?;
        if v.ty == Ty::Empty {
            return Err("let d'une séquence vide".into());
        }
        let name = self.fresh("l");
        let mut env2 = env.clone();
        env2.vars.insert(
            l.var_name.value.local_name().to_string(),
            Var { access: name.clone(), ty: v.ty, const_str: None, dv: v.dv.clone() },
        );
        let body = self.single(&l.return_expr.value, &env2)?;
        if body.ty == Ty::Empty {
            return Err("let renvoyant une séquence vide".into());
        }
        Ok(cd(
            body.ty,
            format!("func({name} {}) {} {{ return {} }}({})", go_ty(v.ty), go_ty(body.ty), body.code, v.code),
            &body.dv,
        ))
    }

    // -------------------------------------------------------------- chemins

    fn try_hoist(&mut self, p: &ast::PathExpr) -> Option<Code> {
        if self.in_function {
            return None;
        }
        let first = &p.steps.first()?.value;
        let is_root = matches!(first, ast::StepExpr::PrimaryExpr(pe)
            if matches!(&pe.value, ast::PrimaryExpr::FunctionCall(f) if f.name.value.local_name() == "root"));
        if !is_root {
            return None;
        }
        let env = self.hoist_env.take()?;
        let res = self.path_inner(p, &env);
        self.hoist_env = Some(env);
        let code = res.ok()?;
        if matches!(code.ty, Ty::Empty | Ty::Node) || code.dv != "d" {
            return Some(code);
        }
        let idx = match self.hoisted.iter().position(|(_, t, c)| *t == code.ty && *c == code.code) {
            Some(i) => i,
            None => {
                self.hoisted.push((format!("h{}", self.hoisted.len()), code.ty, code.code.clone()));
                self.hoisted.len() - 1
            }
        };
        let f = self.hoisted[idx].0.clone();
        Some(c(code.ty, format!("g.{f}()")))
    }

    pub fn path(&mut self, p: &ast::PathExpr, env: &Env) -> R {
        if let Some(h) = self.try_hoist(p) {
            return Ok(h);
        }
        self.path_inner(p, env)
    }

    fn path_inner(&mut self, p: &ast::PathExpr, env: &Env) -> R {
        let steps = &p.steps;
        let mut cur: Option<Code> = None;
        let mut i = 0;
        while i < steps.len() {
            match &steps[i].value {
                ast::StepExpr::AxisStep(ax) => {
                    if is_dos_node(ax) && i + 1 < steps.len() {
                        if let ast::StepExpr::AxisStep(next) = &steps[i + 1].value {
                            if next.axis == ast::Axis::Child && next.predicates.iter().all(|p| !is_positional(&p.value)) {
                                let desc = ast::AxisStep {
                                    axis: ast::Axis::Descendant,
                                    node_test: next.node_test.clone(),
                                    predicates: next.predicates.clone(),
                                };
                                cur = Some(self.axis(cur, &desc, env)?);
                                i += 2;
                                continue;
                            }
                        }
                    }
                    cur = Some(self.axis(cur, ax, env)?);
                }
                ast::StepExpr::PrimaryExpr(pe) => {
                    cur = Some(self.primary_step(cur, &pe.value, &[], env)?);
                }
                ast::StepExpr::PostfixExpr { primary, postfixes } => {
                    cur = Some(self.primary_step(cur, &primary.value, postfixes, env)?);
                }
            }
            i += 1;
        }
        cur.ok_or_else(|| "chemin vide".to_string())
    }

    fn axis(&mut self, cur: Option<Code>, ax: &ast::AxisStep, env: &Env) -> R {
        let src = match cur {
            None => match &env.ctx {
                Some((code, Ty::Node, dv)) => cd(Ty::Node, code.clone(), dv),
                Some(_) => return Err("pas d'axe depuis une valeur atomique".into()),
                None => return Err("pas d'élément de contexte".into()),
            },
            Some(x) => x,
        };
        let dv = src.dv.clone();
        match src.ty {
            Ty::Node => self.step_from(&src.code, ax, env, &dv),
            Ty::Nodes => {
                let p = self.fresh("n");
                let step = self.step_from(&p, ax, env, &dv)?;
                Ok(cd(
                    step.ty,
                    format!("rt.FlatMap({}, func({p} rt.Node) {} {{ return {} }})", src.code, go_ty(step.ty), step.code),
                    &dv,
                ))
            }
            Ty::Empty => Ok(c(Ty::Nodes, "rt.Empty[rt.Node]()")),
            t => Err(format!("étape d'axe sur une valeur de type {t:?}")),
        }
    }

    fn step_from(&mut self, n: &str, ax: &ast::AxisStep, env: &Env, dv: &str) -> R {
        use ast::Axis as A;
        if ax.axis == A::Attribute {
            if !ax.predicates.is_empty() {
                return Err("prédicat sur un attribut".into());
            }
            return match &ax.node_test {
                ast::NodeTest::NameTest(ast::NameTest::Name(name)) => Ok(cd(
                    Ty::Attrs,
                    format!("{dv}.AttrSeq({n}, {}, {})", go_str(name.value.namespace()), go_str(name.value.local_name())),
                    dv,
                )),
                ast::NodeTest::NameTest(ast::NameTest::Star) | ast::NodeTest::KindTest(ast::KindTest::Any) => {
                    Ok(cd(Ty::Attrs, format!("{dv}.AttrValues({n})"), dv))
                }
                _ => Err("test d'attribut non supporté".into()),
            };
        }
        let filter = node_filter(&ax.node_test)?;
        let indexed = dv == "d";
        let base = match (&ax.axis, &filter) {
            (A::Child, Filter::Name(ns, l)) if indexed => format!("ix.Children({n}, {})", self.name_code(ns, l)),
            (A::Descendant, Filter::Name(ns, l)) if indexed => format!("ix.Descendants({n}, {})", self.name_code(ns, l)),
            (axis, f) => {
                let it = match axis {
                    A::Child => format!("{dv}.Children({n})"),
                    A::Self_ => format!("rt.Once({n})"),
                    A::Parent => format!("{dv}.ParentSeq({n})"),
                    A::Ancestor => format!("{dv}.Ancestors({n}, false)"),
                    A::AncestorOrSelf => format!("{dv}.Ancestors({n}, true)"),
                    A::Descendant => format!("{dv}.Descendants({n}, false)"),
                    A::DescendantOrSelf => format!("{dv}.Descendants({n}, true)"),
                    A::FollowingSibling => format!("{dv}.FollowingSiblings({n})"),
                    A::PrecedingSibling => format!("{dv}.PrecedingSiblings({n})"),
                    A::Following => format!("{dv}.Following({n})"),
                    A::Preceding => format!("{dv}.Preceding({n})"),
                    other => return Err(format!("axe {other:?} non supporté")),
                };
                match f {
                    Filter::Any => it,
                    f => {
                        let x = self.fresh("x");
                        let cond = self.filter_cond(f, &x, dv);
                        format!("rt.Filter({it}, func({x} rt.Node) bool {{ return {cond} }})")
                    }
                }
            }
        };
        let mut cur = cd(Ty::Nodes, base, dv);
        for p in &ax.predicates {
            cur = self.predicate(cur, &p.value, env)?;
        }
        Ok(cur)
    }

    fn predicate(&mut self, src: Code, pred: &ast::Expr, env: &Env) -> R {
        let dv = src.dv.clone();
        let src = match src.ty {
            Ty::Node => cd(Ty::Nodes, format!("rt.Once({})", src.code), &dv),
            Ty::Str => c(Ty::StrSeq, format!("rt.Once({})", src.code)),
            Ty::Num => c(Ty::NumSeq, format!("rt.NumSeq({})", src.code)),
            _ => src,
        };
        if let Some(k) = int_literal(pred) {
            if k < 1 {
                return Ok(cd(src.ty, format!("rt.Empty[{}]()", item_ty(src.ty)), &dv));
            }
            return Ok(cd(src.ty, format!("rt.Nth({}, {})", src.code, k - 1), &dv));
        }
        if is_fn_call(pred, "last", 0) {
            return Ok(cd(src.ty, format!("rt.Last({})", src.code), &dv));
        }
        // `$seq[$i + 1]` : position calculée sans dépendre de l'item courant
        let mut no_ctx = env.clone();
        no_ctx.ctx = None;
        if let Ok(x) = self.expr(pred, &no_ctx) {
            if matches!(x.ty, Ty::Num | Ty::NumSeq) {
                return Ok(cd(src.ty, format!("rt.At({}, {})", src.code, to_num(&x)), &dv));
            }
        }
        let p = self.fresh("p");
        let env2 = match src.ty {
            Ty::Nodes => env.with_ctx_doc(&p, Ty::Node, &dv),
            Ty::Attrs | Ty::StrSeq => env.with_ctx(&p, Ty::Str),
            Ty::NumSeq => env.with_ctx(&p, Ty::Num),
            Ty::Empty => return Ok(src),
            t => return Err(format!("prédicat sur {t:?}")),
        };
        let x = self.expr(pred, &env2)?;
        if matches!(x.ty, Ty::Num | Ty::NumSeq) {
            return Err("prédicat positionnel dynamique non supporté".into());
        }
        Ok(cd(
            src.ty,
            format!("rt.Filter({}, func({p} {}) bool {{ return {} }})", src.code, item_ty(src.ty), to_bool(&x)),
            &dv,
        ))
    }

    fn primary_step(&mut self, cur: Option<Code>, prim: &ast::PrimaryExpr, post: &[ast::Postfix], env: &Env) -> R {
        let Some(cur) = cur else {
            let x = self.primary(prim, env)?;
            return self.postfixes(x, post, env);
        };
        self.map_over(cur, env, |g, env| {
            let x = g.primary(prim, env)?;
            g.postfixes(x, post, env)
        })
    }

    fn map_over(&mut self, cur: Code, env: &Env, f: impl FnOnce(&mut Gen, &Env) -> R) -> R {
        let p = self.fresh("m");
        let dv = cur.dv.clone();
        match cur.ty {
            Ty::Node | Ty::Str => {
                let item = cur.ty;
                let r = f(self, &env.with_ctx_doc(&p, item, &dv))?;
                if r.ty == Ty::Empty {
                    return Ok(r);
                }
                if cur.ty == Ty::Str && !r.ty.is_single() {
                    return Err("mapping depuis une chaîne vers une séquence".into());
                }
                Ok(cd(
                    r.ty,
                    format!("func({p} {}) {} {{ return {} }}({})", go_ty(item), go_ty(r.ty), r.code, cur.code),
                    &r.dv,
                ))
            }
            Ty::Nodes => {
                let r = f(self, &env.with_ctx_doc(&p, Ty::Node, &dv))?;
                map_result(&cur.code, &p, Ty::Node, r, true)
            }
            Ty::Attrs | Ty::StrSeq => {
                let r = f(self, &env.with_ctx(&p, Ty::Str))?;
                map_result(&cur.code, &p, Ty::Str, r, true)
            }
            Ty::Empty => Ok(cur),
            t => Err(format!("mapping sur {t:?}")),
        }
    }

    fn postfixes(&mut self, mut x: Code, post: &[ast::Postfix], env: &Env) -> R {
        for p in post {
            match p {
                ast::Postfix::Predicate(e) => x = self.predicate(x, &e.value, env)?,
                _ => return Err("appel dynamique / lookup non supporté".into()),
            }
        }
        Ok(x)
    }

    fn primary(&mut self, p: &ast::PrimaryExpr, env: &Env) -> R {
        match p {
            ast::PrimaryExpr::Literal(l) => literal(l),
            ast::PrimaryExpr::VarRef(name) => {
                let v = env
                    .vars
                    .get(name.local_name())
                    .ok_or_else(|| format!("variable ${} inconnue ou non transpilée", name.local_name()))?;
                Ok(cd(v.ty, v.access.clone(), &v.dv))
            }
            ast::PrimaryExpr::Expr(e) => self.expr_or_empty(&e.value, env),
            ast::PrimaryExpr::ContextItem => match &env.ctx {
                Some((code, ty, dv)) => Ok(cd(*ty, code.clone(), dv)),
                None => Err("pas d'élément de contexte".into()),
            },
            ast::PrimaryExpr::FunctionCall(f) => self.call(f, env),
            _ => Err("expression primaire non supportée (fonction inline, map, array...)".into()),
        }
    }

    // -------------------------------------------------------------- fonctions

    fn arg(&mut self, f: &ast::FunctionCall, i: usize, env: &Env, to: ExpectedType) -> R {
        self.gen_as(&f.arguments[i].value, env, to)
    }

    fn ctx_or_arg(&mut self, f: &ast::FunctionCall, env: &Env, to: ExpectedType) -> R {
        if f.arguments.is_empty() {
            let (code, ty, dv) = env.ctx.clone().ok_or("pas d'élément de contexte")?;
            self.coerce(cd(ty, code, &dv), to)
        } else {
            self.arg(f, 0, env, to)
        }
    }

    fn regex_arg(&mut self, f: &ast::FunctionCall, i: usize, flags: Option<usize>, env: &Env) -> Result<String, String> {
        let pat = const_string(&f.arguments[i].value, env).ok_or("motif regex non constant")?;
        let flags = match flags {
            Some(j) if j < f.arguments.len() => const_string(&f.arguments[j].value, env).ok_or("flags regex non constants")?,
            _ => String::new(),
        };
        let mut go_pat = String::new();
        let fl: String = flags.chars().filter(|c| "ims".contains(*c)).collect();
        if !fl.is_empty() {
            go_pat.push_str(&format!("(?{fl})"));
        }
        if pat.contains("-[") || pat.contains("\\i") || pat.contains("\\c") {
            return Err("classes de caractères XSD (\\i, \\c, soustraction) non supportées".into());
        }
        go_pat.push_str(&pat);
        // RE2 (Go) et la crate regex partagent l'essentiel de la syntaxe : on valide ici.
        regex::Regex::new(&go_pat).map_err(|e| format!("regex invalide : {e}"))?;
        if let Some((name, _)) = self.regexes.iter().find(|(_, p)| *p == go_pat) {
            return Ok(name.clone());
        }
        let name = format!("re{}", self.regexes.len());
        self.regexes.push((name.clone(), go_pat));
        Ok(name)
    }

    /// `document('fichier.xml')` : le fichier est embarqué dans le code généré.
    fn document(&mut self, f: &ast::FunctionCall, env: &Env) -> R {
        let file = const_string(&f.arguments[0].value, env).ok_or("document() : nom de fichier non constant")?;
        if let Some((var, _, _)) = self.docs.iter().find(|(_, p, _)| *p == file) {
            let var = var.clone();
            return Ok(cd(Ty::Node, "rt.Node(0)", &format!("{var}()")));
        }
        let path = self.base_dir.join(&file);
        let content = std::fs::read_to_string(&path).map_err(|e| format!("document('{file}') introuvable : {e}"))?;
        let var = format!("extDoc{}", self.docs.len());
        self.docs.push((var.clone(), file, content));
        Ok(cd(Ty::Node, "rt.Node(0)", &format!("{var}()")))
    }

    fn call(&mut self, f: &ast::FunctionCall, env: &Env) -> R {
        use ExpectedType as E;
        let name = &f.name.value;
        let ns = name.namespace();
        let local = name.local_name();
        let n = f.arguments.len();

        if ns == XS_NAMESPACE {
            if n != 1 {
                return Err(format!("xs:{local} attend 1 argument"));
            }
            let x = self.single(&f.arguments[0].value, env)?;
            return self.xs_cast(local, x);
        }
        if ns != FN_NAMESPACE {
            if let Some((_, go, args, ret)) = NATIVE.iter().find(|(l, ..)| *l == local) {
                if args.len() == n {
                    let mut parts = vec![];
                    for (i, a) in args.iter().enumerate() {
                        parts.push(self.arg(f, i, env, *a)?.code);
                    }
                    return Ok(c(*ret, format!("{go}({})", parts.join(", "))));
                }
            }
            if let Some(sig) = self.funcs.get(&(ns.to_string(), local.to_string())).cloned() {
                if sig.params.len() != n {
                    return Err(format!("{local} : mauvais nombre d'arguments"));
                }
                let mut parts = if sig.hook {
                    vec!["d".to_string()]
                } else {
                    vec!["d".to_string(), "ix".to_string(), "g".to_string()]
                };
                for (i, t) in sig.params.iter().enumerate() {
                    let x = self.single(&f.arguments[i].value, env)?;
                    parts.push(self.coerce_ty(x, *t)?.code);
                }
                return Ok(c(sig.ret, format!("{}({})", sig.go_name, parts.join(", "))));
            }
            return Err(format!("fonction {{{ns}}}{local} inconnue (xsl:function non transpilée)"));
        }

        let bool_ = |s: String| Ok(c(Ty::Bool, s));
        let num = |s: String| Ok(c(Ty::Num, s));
        let str_ = |s: String| Ok(c(Ty::Str, s));
        match (local, n) {
            ("true", 0) => bool_("true".into()),
            ("false", 0) => bool_("false".into()),
            ("not", 1) => bool_(format!("!{}", self.arg(f, 0, env, E::Bool)?.code)),
            ("boolean", 1) => bool_(self.arg(f, 0, env, E::Bool)?.code),
            ("exists", 1) | ("empty", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                let e = exists(&x);
                bool_(if local == "exists" { e } else { format!("!{e}") })
            }
            ("count", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                num(match x.ty {
                    Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => format!("rt.Count({})", x.code),
                    Ty::Empty => "rt.DecInt(0)".into(),
                    Ty::Num => format!("rt.DecBool(({}).Ok)", x.code),
                    _ => "rt.DecInt(1)".into(),
                })
            }
            ("sum", 1) | ("sum", 2) => {
                let x = self.single(&f.arguments[0].value, env)?;
                num(match x.ty {
                    Ty::Nodes => format!("{}.SumNodes({})", x.dv, x.code),
                    Ty::Empty => "rt.DecInt(0)".into(),
                    _ => format!("rt.SumDecs({})", to_num_iter(&x)),
                })
            }
            ("round", 1) => num(format!("rt.Round({})", self.arg(f, 0, env, E::Decimal)?.code)),
            ("round", 2) => num(format!(
                "rt.RoundPrec({}, {})",
                self.arg(f, 0, env, E::Decimal)?.code,
                self.arg(f, 1, env, E::Decimal)?.code
            )),
            ("abs", 1) => num(format!("rt.Abs({})", self.arg(f, 0, env, E::Decimal)?.code)),
            ("floor", 1) => num(format!("rt.Floor({})", self.arg(f, 0, env, E::Decimal)?.code)),
            ("ceiling", 1) => num(format!("rt.Ceiling({})", self.arg(f, 0, env, E::Decimal)?.code)),
            ("number", 0) | ("number", 1) => num(self.ctx_or_arg(f, env, E::Decimal)?.code),
            ("string", 1) if is_number_call(&f.arguments[0].value) => {
                str_(format!("rt.NumToStrNaN({})", self.arg(f, 0, env, E::Decimal)?.code))
            }
            ("string", 0) | ("string", 1) => str_(self.ctx_or_arg(f, env, E::String)?.code),
            ("normalize-space", 0) | ("normalize-space", 1) => {
                str_(format!("rt.NormalizeSpace({})", self.ctx_or_arg(f, env, E::String)?.code))
            }
            ("string-length", 0) | ("string-length", 1) => {
                num(format!("rt.StringLength({})", self.ctx_or_arg(f, env, E::String)?.code))
            }
            ("upper-case", 1) => str_(format!("rt.UpperCase({})", self.arg(f, 0, env, E::String)?.code)),
            ("lower-case", 1) => str_(format!("rt.LowerCase({})", self.arg(f, 0, env, E::String)?.code)),
            ("starts-with", 2) | ("ends-with", 2) | ("contains", 2) => {
                let m = match local {
                    "starts-with" => "strings.HasPrefix",
                    "ends-with" => "strings.HasSuffix",
                    _ => "strings.Contains",
                };
                let a = self.arg(f, 0, env, E::String)?.code;
                let b = self.arg(f, 1, env, E::String)?.code;
                bool_(format!("{m}({a}, {b})"))
            }
            ("substring-after", 2) | ("substring-before", 2) => {
                let a = self.arg(f, 0, env, E::String)?.code;
                let b = self.arg(f, 1, env, E::String)?.code;
                let fname = if local == "substring-after" { "rt.SubstringAfter" } else { "rt.SubstringBefore" };
                str_(format!("{fname}({a}, {b})"))
            }
            ("substring", 2) | ("substring", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let start = self.arg(f, 1, env, E::Decimal)?.code;
                let (has, len) =
                    if n == 3 { ("true", self.arg(f, 2, env, E::Decimal)?.code) } else { ("false", "rt.Dec{}".into()) };
                str_(format!("rt.Substring({s}, {start}, {has}, {len})"))
            }
            ("translate", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let a = self.arg(f, 1, env, E::String)?.code;
                let b = self.arg(f, 2, env, E::String)?.code;
                str_(format!("rt.Translate({s}, {a}, {b})"))
            }
            ("concat", _) if n >= 2 => {
                let mut parts = vec![];
                for i in 0..n {
                    parts.push(self.arg(f, i, env, E::String)?.code);
                }
                str_(format!("({})", parts.join(" + ")))
            }
            ("string-join", 1) | ("string-join", 2) => {
                let x = self.single(&f.arguments[0].value, env)?;
                let sep = if n == 2 { self.arg(f, 1, env, E::String)?.code } else { "\"\"".into() };
                str_(format!("rt.StringJoin({}, {sep})", to_str_iter(&x)))
            }
            ("matches", 2) | ("matches", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(2), env)?;
                bool_(format!("{re}.MatchString({s})"))
            }
            ("replace", 3) | ("replace", 4) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(3), env)?;
                let rep = const_string(&f.arguments[2].value, env).ok_or("remplacement non constant")?;
                str_(format!("rt.Replace({s}, {re}, {})", go_str(&rep)))
            }
            ("tokenize", 2) | ("tokenize", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(2), env)?;
                Ok(c(Ty::StrSeq, format!("rt.Tokenize({s}, {re})")))
            }
            ("string-to-codepoints", 1) => {
                Ok(c(Ty::NumSeq, format!("rt.Codepoints({})", self.arg(f, 0, env, E::String)?.code)))
            }
            ("codepoints-to-string", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                str_(format!("rt.CodepointsToString({})", to_num_iter(&x)))
            }
            ("distinct-values", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                Ok(c(Ty::StrSeq, format!("rt.Distinct({})", to_str_iter(&x))))
            }
            ("reverse", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                match x.ty {
                    Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => {
                        Ok(cd(x.ty, format!("rt.Reverse({})", x.code), &x.dv))
                    }
                    _ => Ok(x),
                }
            }
            ("format-integer", 2) => {
                let x = self.arg(f, 0, env, E::Decimal)?.code;
                let pic = const_string(&f.arguments[1].value, env).ok_or("image non constante")?;
                if !pic.chars().all(|c| c.is_ascii_digit()) {
                    return Err(format!("format-integer: image '{pic}' non supportée"));
                }
                str_(format!("rt.FormatInteger({x}, {})", go_str(&pic)))
            }
            ("local-name", _) | ("name", _) if n <= 1 => {
                let (node, dv) = self.ctx_or_arg_node(f, env)?;
                let m = if local == "name" { "Name" } else { "LocalName" };
                str_(format!("func() string {{ if n, ok := rt.First({node}); ok {{ return {dv}.{m}(n) }}; return \"\" }}()"))
            }
            ("root", 0) | ("root", 1) => match &env.ctx {
                Some((_, Ty::Node, dv)) => Ok(cd(Ty::Node, "rt.Node(0)", dv)),
                _ => Err("'/' sans nœud de contexte".into()),
            },
            ("document", 1) | ("doc", 1) => self.document(f, env),
            ("current-date", 0) => Err("current-date() non supporté (résultat non reproductible)".into()),
            _ => Err(format!("fonction {local}#{n} non supportée")),
        }
    }

    /// Pour local-name()/name() : (séquence de nœuds, document).
    fn ctx_or_arg_node(&mut self, f: &ast::FunctionCall, env: &Env) -> Result<(String, String), String> {
        if f.arguments.is_empty() {
            match &env.ctx {
                Some((code, Ty::Node, dv)) => Ok((format!("rt.Once({code})"), dv.clone())),
                _ => Err("local-name() sans nœud de contexte".into()),
            }
        } else {
            let x = self.single(&f.arguments[0].value, env)?;
            Ok((to_nodes(&x)?, x.dv))
        }
    }
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

pub enum Filter {
    Any,
    Element,
    Text,
    Name(String, String),
    Ns(String),
    Local(String),
}

pub fn node_filter(t: &ast::NodeTest) -> Result<Filter, String> {
    Ok(match t {
        ast::NodeTest::NameTest(ast::NameTest::Name(n)) => {
            Filter::Name(n.value.namespace().to_string(), n.value.local_name().to_string())
        }
        ast::NodeTest::NameTest(ast::NameTest::Star) => Filter::Element,
        ast::NodeTest::NameTest(ast::NameTest::Namespace(ns)) => Filter::Ns(ns.clone()),
        ast::NodeTest::NameTest(ast::NameTest::LocalName(l)) => Filter::Local(l.clone()),
        ast::NodeTest::KindTest(ast::KindTest::Any) => Filter::Any,
        ast::NodeTest::KindTest(ast::KindTest::Text) => Filter::Text,
        ast::NodeTest::KindTest(ast::KindTest::Element(None)) => Filter::Element,
        other => return Err(format!("test de nœud non supporté : {other:?}")),
    })
}

pub fn is_dos_node(ax: &ast::AxisStep) -> bool {
    ax.axis == ast::Axis::DescendantOrSelf
        && ax.node_test == ast::NodeTest::KindTest(ast::KindTest::Any)
        && ax.predicates.is_empty()
}

fn single_of(e: &ast::Expr) -> Option<&ast::ExprSingle> {
    if e.0.len() == 1 { Some(&e.0[0].value) } else { None }
}

fn primary_of(e: &ast::ExprSingle) -> Option<&ast::PrimaryExpr> {
    match e {
        ast::ExprSingle::Path(p) if p.steps.len() == 1 => match &p.steps[0].value {
            ast::StepExpr::PrimaryExpr(pe) => Some(&pe.value),
            _ => None,
        },
        _ => None,
    }
}

fn int_literal(e: &ast::Expr) -> Option<i64> {
    match primary_of(single_of(e)?)? {
        ast::PrimaryExpr::Literal(ast::Literal::Integer(i)) => i.to_string().parse().ok(),
        _ => None,
    }
}

fn is_fn_call(e: &ast::Expr, name: &str, arity: usize) -> bool {
    match single_of(e).and_then(primary_of) {
        Some(ast::PrimaryExpr::FunctionCall(f)) => f.name.value.local_name() == name && f.arguments.len() == arity,
        _ => false,
    }
}

fn is_number_call(e: &ast::ExprSingle) -> bool {
    matches!(primary_of(e), Some(ast::PrimaryExpr::FunctionCall(f)) if f.name.value.local_name() == "number")
}

pub fn is_positional(e: &ast::Expr) -> bool {
    int_literal(e).is_some() || is_fn_call(e, "last", 0)
}

fn const_string(e: &ast::ExprSingle, env: &Env) -> Option<String> {
    match primary_of(e)? {
        ast::PrimaryExpr::Literal(ast::Literal::String(s)) => Some(s.clone()),
        ast::PrimaryExpr::VarRef(n) => env.vars.get(n.local_name())?.const_str.clone(),
        ast::PrimaryExpr::Expr(e) => const_string(single_of(e.value.as_ref()?)?, env),
        _ => None,
    }
}

pub fn literal_string(x: &ast::XPath) -> Option<String> {
    const_string(single_of(&x.0.value)?, &Env::default())
}

fn literal(l: &ast::Literal) -> R {
    Ok(match l {
        ast::Literal::String(s) => c(Ty::Str, go_str(s)),
        ast::Literal::Integer(i) => {
            let v: i64 = i.to_string().parse().map_err(|_| "entier trop grand")?;
            c(Ty::Num, format!("rt.DecInt({v})"))
        }
        ast::Literal::Decimal(d) => dec_lit(d.mantissa(), d.scale())?,
        ast::Literal::Double(f) => {
            let d = rust_decimal::Decimal::from_f64_retain(f.0).ok_or("double non représentable")?;
            dec_lit(d.mantissa(), d.scale())?
        }
    })
}

fn dec_lit(m: i128, s: u32) -> R {
    if let Ok(m) = i64::try_from(m) {
        Ok(c(Ty::Num, format!("rt.DecLit({m}, {s})")))
    } else {
        let d = rust_decimal::Decimal::from_i128_with_scale(m, s);
        Ok(c(Ty::Num, format!("rt.ParseDec({})", go_str(&d.to_string()))))
    }
}

/// `iter` mappé par `body` (closure Go de paramètre `p`).
fn map_result(iter: &str, p: &str, item: Ty, body: Code, path_step: bool) -> R {
    let it = go_ty(item);
    Ok(match body.ty {
        Ty::Num if path_step => c(Ty::NumSeq, format!("rt.MapDec({iter}, func({p} {it}) rt.Dec {{ return {} }})", body.code)),
        Ty::Node | Ty::Str | Ty::Num => {
            let seq = match body.ty {
                Ty::Node => Ty::Nodes,
                Ty::Str => Ty::StrSeq,
                _ => Ty::NumSeq,
            };
            cd(seq, format!("rt.Map({iter}, func({p} {it}) {} {{ return {} }})", go_ty(body.ty), body.code), &body.dv)
        }
        Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => cd(
            body.ty,
            format!("rt.FlatMap({iter}, func({p} {it}) {} {{ return {} }})", go_ty(body.ty), body.code),
            &body.dv,
        ),
        Ty::Empty => c(Ty::Empty, ""),
        // `a/(b = 'x')` en position booléenne : valeur effective de l'unique item
        Ty::Bool => c(Ty::Bool, format!("rt.Any({iter}, func({p} {it}) bool {{ return {} }})", body.code)),
    })
}

fn sequence(parts: Vec<Code>) -> R {
    let parts: Vec<Code> = parts.into_iter().filter(|p| p.ty != Ty::Empty).collect();
    if parts.is_empty() {
        return Ok(c(Ty::Empty, ""));
    }
    if parts.len() == 1 {
        return Ok(parts.into_iter().next().unwrap());
    }
    let all = |f: &dyn Fn(Ty) -> bool| parts.iter().all(|p| f(p.ty));
    if all(&|t| t == Ty::Str) {
        let items: Vec<_> = parts.iter().map(|p| p.code.clone()).collect();
        return Ok(c(Ty::StrSeq, format!("rt.Of({})", items.join(", "))));
    }
    if all(&|t| t == Ty::Num) {
        let items: Vec<_> = parts.iter().map(|p| p.code.clone()).collect();
        return Ok(c(Ty::NumSeq, format!("rt.Of({})", items.join(", "))));
    }
    let (ty, conv): (Ty, fn(&Code) -> Result<String, String>) = if all(&|t| matches!(t, Ty::Node | Ty::Nodes)) {
        (Ty::Nodes, to_nodes)
    } else if all(&|t| matches!(t, Ty::Num | Ty::NumSeq)) {
        (Ty::NumSeq, |x| Ok(to_num_iter(x)))
    } else {
        (Ty::StrSeq, |x| Ok(to_str_iter(x)))
    };
    let mut code = conv(&parts[0])?;
    for p in &parts[1..] {
        code = format!("rt.Chain({code}, {})", conv(p)?);
    }
    Ok(cd(ty, code, &parts[0].dv))
}

fn unify(a: Code, b: Code) -> Result<(Code, Code), String> {
    if a.ty == b.ty && a.ty != Ty::Empty {
        return Ok((a, b));
    }
    let seq_of = |t: Ty| match t {
        Ty::Node | Ty::Nodes => Some(Ty::Nodes),
        Ty::Str | Ty::StrSeq | Ty::Attrs => Some(Ty::StrSeq),
        Ty::Num | Ty::NumSeq => Some(Ty::NumSeq),
        _ => None,
    };
    let lift = |x: &Code, t: Ty| -> Result<Code, String> {
        Ok(match t {
            Ty::Nodes => cd(t, to_nodes(x)?, &x.dv),
            Ty::StrSeq => c(t, to_str_iter(x)),
            Ty::NumSeq => c(t, to_num_iter(x)),
            Ty::Num => c(t, to_num(x)),
            Ty::Str => c(t, to_str(x)),
            Ty::Bool => c(t, to_bool(x)),
            _ => unreachable!(),
        })
    };
    if a.ty == Ty::Empty && b.ty == Ty::Empty {
        return Ok((c(Ty::Nodes, to_nodes(&a)?), c(Ty::Nodes, to_nodes(&b)?)));
    }
    if a.ty == Ty::Empty || b.ty == Ty::Empty {
        let other = if a.ty == Ty::Empty { b.ty } else { a.ty };
        let t = match other {
            Ty::Num | Ty::Str | Ty::Bool => other,
            _ => seq_of(other).unwrap_or(Ty::Nodes),
        };
        return Ok((lift(&a, t)?, lift(&b, t)?));
    }
    let t = if a.ty.is_single() && b.ty.is_single() {
        if a.ty == Ty::Bool || b.ty == Ty::Bool {
            Ty::Bool
        } else if a.ty == Ty::Num && b.ty == Ty::Num {
            Ty::Num
        } else {
            Ty::Str
        }
    } else {
        match (seq_of(a.ty), seq_of(b.ty)) {
            (Some(x), Some(y)) if x == y => x,
            _ => Ty::StrSeq,
        }
    };
    Ok((lift(&a, t)?, lift(&b, t)?))
}

fn exists(x: &Code) -> String {
    match x.ty {
        Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => format!("rt.Exists({})", x.code),
        Ty::Num => format!("({}).Ok", x.code),
        Ty::Empty => "false".into(),
        _ => "true".into(),
    }
}

/// Comparaison générale (existentielle) : catégorie numérique, booléenne ou chaîne.
fn compare(l: &Code, r: &Code, op: &str) -> R {
    if l.ty == Ty::Empty || r.ty == Ty::Empty {
        return Ok(c(Ty::Bool, "false"));
    }
    let numeric = |t: Ty| matches!(t, Ty::Num | Ty::NumSeq);
    let (to_scalar, to_iter, kind): (fn(&Code) -> String, fn(&Code) -> String, &str) =
        if numeric(l.ty) || numeric(r.ty) {
            (to_num, to_num_iter, "Num")
        } else if l.ty == Ty::Bool || r.ty == Ty::Bool {
            (to_opt_bool, to_bool_iter, "Bool")
        } else {
            (to_str, to_str_iter, "Str")
        };
    let code = match (l.ty.is_single(), r.ty.is_single()) {
        (true, true) => format!("rt.Cmp{kind}({}, {}, rt.{op})", to_scalar(l), to_scalar(r)),
        (false, true) => format!("rt.Any{kind}({}, {}, rt.{op})", to_iter(l), to_scalar(r)),
        (true, false) => format!("rt.Any{kind}({}, {}, rt.Flip(rt.{op}))", to_iter(r), to_scalar(l)),
        (false, false) => format!("rt.Any{kind}2({}, {}, rt.{op})", to_iter(l), to_iter(r)),
    };
    Ok(c(Ty::Bool, code))
}

pub fn to_bool(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Bool => v.clone(),
        Ty::Node => "true".into(),
        Ty::Nodes | Ty::Attrs => format!("rt.Exists({v})"),
        Ty::Str => format!("({v} != \"\")"),
        Ty::Num => format!("rt.NumEbv({v})"),
        Ty::StrSeq => format!("rt.EbvStrs({v})"),
        Ty::NumSeq => format!("rt.EbvNums({v})"),
        Ty::Empty => "false".into(),
    }
}

pub fn to_str(x: &Code) -> String {
    let v = &x.code;
    let dv = &x.dv;
    match x.ty {
        Ty::Str => v.clone(),
        Ty::Node => format!("{dv}.StringValue({v})"),
        Ty::Nodes => format!("{dv}.FirstString({v})"),
        Ty::Attrs | Ty::StrSeq => format!("rt.FirstStr({v})"),
        Ty::Num => format!("rt.NumToStr({v})"),
        Ty::Bool => format!("rt.BoolStr({v})"),
        Ty::NumSeq => format!("rt.NumToStr(rt.FirstNum({v}))"),
        Ty::Empty => "\"\"".into(),
    }
}

pub fn to_num(x: &Code) -> String {
    let v = &x.code;
    let dv = &x.dv;
    match x.ty {
        Ty::Num => v.clone(),
        Ty::Node => format!("{dv}.NodeDec({v})"),
        Ty::Nodes => format!("{dv}.FirstDec({v})"),
        Ty::Attrs | Ty::StrSeq => format!("rt.ParseDec(rt.FirstStr({v}))"),
        Ty::Str => format!("rt.ParseDec({v})"),
        Ty::Bool => format!("rt.DecBool({v})"),
        Ty::NumSeq => format!("rt.FirstNum({v})"),
        Ty::Empty => "rt.Dec{}".into(),
    }
}

fn to_opt_bool(x: &Code) -> String {
    match x.ty {
        Ty::Bool => format!("rt.BoolOpt({})", x.code),
        Ty::Num => format!("rt.BoolOpt({})", to_bool(x)),
        _ => format!("rt.UntypedBool({})", to_str(x)),
    }
}

pub fn to_nodes(x: &Code) -> Result<String, String> {
    Ok(match x.ty {
        Ty::Nodes => x.code.clone(),
        Ty::Node => format!("rt.Once({})", x.code),
        Ty::Empty => "rt.Empty[rt.Node]()".into(),
        t => return Err(format!("séquence de nœuds attendue, trouvé {t:?}")),
    })
}

pub fn to_str_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::StrSeq | Ty::Attrs => v.clone(),
        Ty::Nodes => format!("{}.Strings({v})", x.dv),
        Ty::NumSeq => format!("rt.NumStrs({v})"),
        Ty::Empty => "rt.Empty[string]()".into(),
        _ => format!("rt.Once({})", to_str(x)),
    }
}

pub fn to_num_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::NumSeq => v.clone(),
        Ty::Nodes => format!("{}.Decs({v})", x.dv),
        Ty::Attrs | Ty::StrSeq => format!("rt.ParseDecs({v})"),
        Ty::Num => format!("rt.NumSeq({v})"),
        Ty::Empty => "rt.Empty[rt.Dec]()".into(),
        _ => format!("rt.Once({})", to_num(x)),
    }
}

fn to_bool_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Nodes => format!("{}.Bools({v})", x.dv),
        Ty::Attrs | Ty::StrSeq => format!("rt.StrBools({v})"),
        Ty::NumSeq => format!("rt.NumBools({v})"),
        Ty::Empty => "rt.Empty[rt.OptBool]()".into(),
        _ => format!("rt.Once({})", to_opt_bool(x)),
    }
}
