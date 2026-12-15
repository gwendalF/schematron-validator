//! Transpileur AST XPath (`xee-xpath-ast`) -> expressions Rust.
//!
//! Chaque sous-expression produit un `Code { ty, code }` où `code` est une
//! expression Rust dont le type dépend de `ty` :
//!
//! | Ty       | Type Rust                                              |
//! |----------|--------------------------------------------------------|
//! | Node     | `Node<'a, 'i>` (un seul nœud, toujours présent)        |
//! | Nodes    | `impl Iterator<Item = Node<'a, 'i>> + Clone`           |
//! | Attrs    | `impl Iterator<Item = &'a str> + Clone`                |
//! | Str      | `Cow<'a, str>`                                         |
//! | Num      | `Option<Decimal>` (None = vide / NaN)                  |
//! | Bool     | `bool`                                                 |
//! | StrSeq   | `impl Iterator<Item = Cow<'a, str>> + Clone`           |
//! | NumSeq   | `impl Iterator<Item = Option<Decimal>> + Clone`        |
//! | Empty    | `()` (séquence vide connue statiquement)               |
//!
//! Le type attendu (`ExpectedType`) est propagé par l'appelant : on ne fait
//! une conversion que lorsqu'elle est nécessaire, et les opérandes déjà du
//! bon type sont utilisés tels quels.

use std::cell::RefCell;
use std::collections::HashMap;

use xee_xpath_ast::ast;
use xot::xmlname::NameStrInfo;
use xee_xpath_ast::{FN_NAMESPACE, XS_NAMESPACE};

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

/// Type attendu par le contexte d'utilisation d'une expression.
#[allow(dead_code)]
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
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
    /// Les nœuds viennent d'un document externe (`document()`) : pas d'index de noms.
    pub foreign: bool,
}

fn c(ty: Ty, code: impl Into<String>) -> Code {
    Code { ty, code: code.into(), foreign: false }
}

fn cf(ty: Ty, code: impl Into<String>, foreign: bool) -> Code {
    Code { ty, code: code.into(), foreign }
}

#[derive(Clone, Debug)]
pub struct Var {
    /// Expression Rust qui produit une valeur fraîche (clone d'itérateur, copie, ...).
    pub access: String,
    pub ty: Ty,
    /// Valeur constante si la variable vaut un littéral chaîne (utile pour les regex).
    pub const_str: Option<String>,
    pub foreign: bool,
}

impl Var {
    pub fn new(access: impl Into<String>, ty: Ty) -> Var {
        Var { access: access.into(), ty, const_str: None, foreign: false }
    }
}

#[derive(Clone, Debug, Default)]
pub struct Env {
    /// Élément de contexte (`.`) : expression Rust + type (`Node` ou `Str`).
    pub ctx: Option<(String, Ty)>,
    /// le nœud de contexte vient d'un document externe
    pub ctx_foreign: bool,
    pub vars: HashMap<String, Var>,
}

impl Env {
    pub fn with_ctx(&self, code: impl Into<String>, ty: Ty) -> Env {
        self.with_ctx_f(code, ty, false)
    }
    pub fn with_ctx_f(&self, code: impl Into<String>, ty: Ty, foreign: bool) -> Env {
        let mut e = self.clone();
        e.ctx = Some((code.into(), ty));
        e.ctx_foreign = foreign;
        e
    }
}

pub type R = Result<Code, String>;

/// Fonctions `u:*` (namespace déclaré dans le .sch) implémentées dans `runtime::ext`.
/// (nom local, fonction Rust, types d'arguments attendus, type retour)
const NATIVE: &[(&str, &str, &[ExpectedType], Ty)] = &[
    ("gln", "rt::ext::gln", &[ExpectedType::String], Ty::Bool),
    ("slack", "rt::ext::slack", &[ExpectedType::Decimal, ExpectedType::Decimal, ExpectedType::Decimal], Ty::Bool),
    ("mod11", "rt::ext::mod11", &[ExpectedType::String], Ty::Bool),
    ("mod97-0208", "rt::ext::mod97_0208", &[ExpectedType::String], Ty::Bool),
    ("abn", "rt::ext::abn", &[ExpectedType::String], Ty::Bool),
    ("TinVerification", "rt::ext::tin_verification", &[ExpectedType::String], Ty::Bool),
    ("checkSEOrgnr", "rt::ext::check_se_orgnr", &[ExpectedType::String], Ty::Bool),
    ("mod89-LU_VAT", "rt::ext::mod89_lu_vat", &[ExpectedType::String], Ty::Bool),
    ("check-lux-0240", "rt::ext::check_lux_0240", &[ExpectedType::String], Ty::Bool),
    ("checkCodiceIPA", "rt::ext::check_codice_ipa", &[ExpectedType::String], Ty::Bool),
    ("checkCF", "rt::ext::check_cf", &[ExpectedType::String], Ty::Bool),
    ("checkCF16", "rt::ext::check_cf16", &[ExpectedType::String], Ty::Bool),
    ("checkPIVA", "rt::ext::check_piva", &[ExpectedType::String], Ty::Num),
    ("checkPIVAseIT", "rt::ext::check_piva_se_it", &[ExpectedType::String], Ty::Bool),
];

pub struct Gen {
    counter: usize,
    /// Regex statiques à émettre : (nom de la static, motif Rust).
    pub regexes: Vec<(String, String)>,
    /// Environnement (variables globales, contexte = racine) utilisé pour « sortir »
    /// les chemins absolus (`//x`, `/*/y`) des règles : ils ne dépendent pas du nœud
    /// courant et sont calculés une seule fois par document, à la demande.
    pub hoist_env: Option<Env>,
    /// Sous-expressions sorties : (champ de Globals, type, code).
    pub hoisted: Vec<(String, Ty, String)>,
    /// xsl:function connues : (namespace, local) -> signature
    pub funcs: HashMap<(String, String), FnSig>,
    /// documents externes (`document('x.xml')`) : (static Rust, chemin absolu)
    pub docs: Vec<(String, String)>,
    pub base_dir: std::path::PathBuf,
    /// vrai pendant la génération d'une xsl:function (ni `g`, ni hoisting)
    pub in_function: bool,
}

/// Signature d'une xsl:function : transpilée (`fn_*`) ou écrite à la main (hook).
#[derive(Clone, Debug)]
pub struct FnSig {
    pub rust_name: String,
    pub params: Vec<Ty>,
    pub ret: Ty,
    pub hook: bool,
}

impl Gen {
    pub fn new() -> Self {
        Gen {
            counter: 0,
            regexes: vec![],
            hoist_env: None,
            hoisted: vec![],
            funcs: HashMap::new(),
            docs: vec![],
            base_dir: Default::default(),
            in_function: false,
        }
    }

    /// Tente de calculer un chemin absolu une fois par document (champ `OnceCell` de Globals).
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
        if matches!(code.ty, Ty::Empty | Ty::Node) || code.foreign {
            return Some(code);
        }
        let idx = match self.hoisted.iter().position(|(_, t, c)| *t == code.ty && *c == code.code) {
            Some(i) => i,
            None => {
                self.hoisted.push((format!("h{}", self.hoisted.len()), code.ty, code.code.clone()));
                self.hoisted.len() - 1
            }
        };
        let f = &self.hoisted[idx].0;
        let access = match code.ty {
            Ty::Nodes | Ty::Attrs | Ty::NumSeq => format!("g.{f}.get_or_init(|| hoist_{f}(g)).iter().copied()"),
            Ty::StrSeq => format!("g.{f}.get_or_init(|| hoist_{f}(g)).iter().cloned()"),
            Ty::Str => format!("g.{f}.get_or_init(|| hoist_{f}(g)).clone()"),
            _ => format!("*g.{f}.get_or_init(|| hoist_{f}(g))"),
        };
        Some(c(code.ty, access))
    }

    pub fn fresh(&mut self, p: &str) -> String {
        self.counter += 1;
        format!("{p}{}", self.counter)
    }

    // -----------------------------------------------------------------------
    // Conversions
    // -----------------------------------------------------------------------

    pub fn coerce(&mut self, x: Code, to: ExpectedType) -> R {
        Ok(match to {
            ExpectedType::Any => x,
            ExpectedType::Bool => c(Ty::Bool, to_bool(&x)),
            ExpectedType::String => c(Ty::Str, to_str(&x)),
            ExpectedType::Decimal => c(Ty::Num, to_num(&x)),
            ExpectedType::NodeList => c(Ty::Nodes, to_nodes(&x)?),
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

    // -----------------------------------------------------------------------
    // Expressions
    // -----------------------------------------------------------------------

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
            None => Ok(c(Ty::Empty, "()")),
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
                        code = format!("rt::neg({code})");
                    }
                }
                Ok(c(Ty::Num, code))
            }
            ast::ApplyOperator::Castable(t) => {
                let s = to_str(&x);
                let f = match t.name.value.local_name() {
                    "integer" => "rt::castable_int",
                    "decimal" | "double" | "float" => "rt::castable_dec",
                    "date" => "rt::is_date",
                    "string" => return Ok(c(Ty::Bool, "true")),
                    other => return Err(format!("castable as xs:{other} non supporté")),
                };
                Ok(c(Ty::Bool, format!("{f}(&{s})")))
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
        // xs:date(()) / xs:string(()) valent () (et non "") : on garde une séquence
        // quand l'argument peut être vide, pour que les comparaisons restent fausses.
        if matches!(ty, "date" | "string") && matches!(x.ty, Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::Empty) {
            let it = to_str_iter(&x);
            return Ok(if ty == "date" {
                c(Ty::StrSeq, format!("({it}).map(rt::to_date)"))
            } else {
                c(Ty::StrSeq, it)
            });
        }
        Ok(match ty {
            "decimal" | "double" | "float" | "numeric" => c(Ty::Num, to_num(&x)),
            "integer" | "int" | "long" | "short" | "nonNegativeInteger" | "positiveInteger" => match x.ty {
                Ty::Num | Ty::NumSeq => c(Ty::Num, format!("rt::to_integer({})", to_num(&x))),
                _ => c(Ty::Num, format!("rt::parse_int(&{})", to_str(&x))),
            },
            "string" | "normalizedString" | "token" | "anyURI" | "untypedAtomic" => c(Ty::Str, to_str(&x)),
            "date" => c(Ty::Str, format!("rt::to_date({})", to_str(&x))),
            "boolean" => match x.ty {
                Ty::Bool => x,
                Ty::Num => c(Ty::Bool, to_bool(&x)),
                _ => c(Ty::Bool, format!("rt::untyped_bool(&{}) == Some(true)", to_str(&x))),
            },
            other => return Err(format!("cast vers xs:{other} non supporté")),
        })
    }

    fn binary(&mut self, b: &ast::BinaryExpr, env: &Env) -> R {
        use ast::BinaryOperator as B;
        let l = self.path(&b.left, env)?;
        let r = self.path(&b.right, env)?;
        let op = |o: &str| o.to_string();
        Ok(match b.operator {
            B::And => c(Ty::Bool, format!("({} && {})", to_bool(&l), to_bool(&r))),
            B::Or => c(Ty::Bool, format!("({} || {})", to_bool(&l), to_bool(&r))),
            B::GenEq | B::ValueEq => compare(&l, &r, &op("Eq"))?,
            B::GenNe | B::ValueNe => compare(&l, &r, &op("Ne"))?,
            B::GenLt | B::ValueLt => compare(&l, &r, &op("Lt"))?,
            B::GenLe | B::ValueLe => compare(&l, &r, &op("Le"))?,
            B::GenGt | B::ValueGt => compare(&l, &r, &op("Gt"))?,
            B::GenGe | B::ValueGe => compare(&l, &r, &op("Ge"))?,
            B::Add => c(Ty::Num, format!("rt::add({}, {})", to_num(&l), to_num(&r))),
            B::Sub => c(Ty::Num, format!("rt::sub({}, {})", to_num(&l), to_num(&r))),
            B::Mul => c(Ty::Num, format!("rt::mul({}, {})", to_num(&l), to_num(&r))),
            B::Div => c(Ty::Num, format!("rt::div({}, {})", to_num(&l), to_num(&r))),
            B::IntDiv => c(Ty::Num, format!("rt::idiv({}, {})", to_num(&l), to_num(&r))),
            B::Mod => c(Ty::Num, format!("rt::modulo({}, {})", to_num(&l), to_num(&r))),
            B::Concat => c(Ty::Str, format!("Cow::<'a, str>::Owned([&*{}, &*{}].concat())", to_str(&l), to_str(&r))),
            B::Range => c(Ty::NumSeq, format!("rt::range({}, {})", to_num(&l), to_num(&r))),
            B::Union => cf(Ty::Nodes, format!("({}).chain({})", to_nodes(&l)?, to_nodes(&r)?), l.foreign),
            other => return Err(format!("opérateur {other:?} non supporté")),
        })
    }

    fn if_(&mut self, i: &ast::IfExpr, env: &Env) -> R {
        let cond = self.expr(&i.condition.value, env)?;
        let a = self.single(&i.then.value, env)?;
        let b = self.single(&i.else_.value, env)?;
        let cond = to_bool(&cond);
        let (a, b) = unify(a, b)?;
        if a.ty.is_single() || a.ty == Ty::Empty {
            Ok(c(a.ty, format!("(if {cond} {{ {} }} else {{ {} }})", a.code, b.code)))
        } else {
            Ok(c(a.ty, format!("(if {cond} {{ rt::Either::L({}) }} else {{ rt::Either::R({}) }})", a.code, b.code)))
        }
    }

    /// Lie une variable d'itération (`some`, `every`, `for`) et renvoie (param, env).
    /// Renvoie (motif du paramètre de closure, prologue du corps, séquence, env, type de l'item).
    /// Une chaîne est re-liée par référence dans le corps : les closures imbriquées
    /// capturent alors une référence (Copy) et non la `Cow` elle-même.
    fn bind_item(&mut self, seq: &Code, name: &str, env: &Env) -> Result<(String, String, String, Env, Ty), String> {
        let p = self.fresh("v");
        let (item_ty, param, pro, access, iter) = match seq.ty {
            Ty::Node | Ty::Nodes => (Ty::Node, p.clone(), String::new(), p.clone(), to_nodes(seq)?),
            Ty::Attrs => (Ty::Str, p.clone(), String::new(), format!("Cow::<'a, str>::Borrowed({p})"), seq.code.clone()),
            Ty::Str | Ty::StrSeq => {
                (Ty::Str, format!("{p}_v"), format!("let {p} = &{p}_v; "), format!("Cow::clone({p})"), to_str_iter(seq))
            }
            Ty::Num | Ty::NumSeq => (Ty::Num, p.clone(), String::new(), p.clone(), to_num_iter(seq)),
            Ty::Empty => (Ty::Node, p.clone(), String::new(), p.clone(), to_nodes(seq)?),
            Ty::Bool => return Err("itération sur un booléen".into()),
        };
        let mut env = env.clone();
        env.vars.insert(name.to_string(), Var { access, ty: item_ty, const_str: None, foreign: seq.foreign });
        Ok((param, pro, iter, env, item_ty))
    }

    fn quantified(&mut self, q: &ast::QuantifiedExpr, env: &Env) -> R {
        let seq = self.single(&q.var_expr.value, env)?;
        let (p, pro, iter, env2, _) = self.bind_item(&seq, q.var_name.value.local_name(), env)?;
        let body = self.gen_as(&q.satisfies_expr.value, &env2, ExpectedType::Bool)?;
        let m = if q.quantifier == ast::Quantifier::Some { "any" } else { "all" };
        Ok(c(Ty::Bool, format!("({iter}).{m}(move |{p}| {{ {pro}{} }})", body.code)))
    }

    fn for_(&mut self, f: &ast::ForExpr, env: &Env) -> R {
        let seq = self.single(&f.var_expr.value, env)?;
        let (p, pro, iter, env2, _) = self.bind_item(&seq, f.var_name.value.local_name(), env)?;
        let mut body = self.single(&f.return_expr.value, &env2)?;
        if !pro.is_empty() {
            body.code = format!("{{ {pro}{} }}", body.code);
        }
        map_result(&iter, &p, body)
    }

    fn let_(&mut self, l: &ast::LetExpr, env: &Env) -> R {
        let v = self.single(&l.var_expr.value, env)?;
        let name = self.fresh("l");
        let mut env2 = env.clone();
        let (bind, access) = bind_local(&name, &v);
        env2.vars.insert(l.var_name.value.local_name().to_string(), Var { access, ty: v.ty, const_str: None, foreign: v.foreign });
        let body = self.single(&l.return_expr.value, &env2)?;
        if !body.ty.is_single() {
            return Err("let XPath retournant une séquence non supporté".into());
        }
        Ok(c(body.ty, format!("{{ {bind} {} }}", body.code)))
    }

    // -----------------------------------------------------------------------
    // Chemins
    // -----------------------------------------------------------------------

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
                    // `//nom` == descendant::nom (si pas de prédicat positionnel)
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
                Some((code, Ty::Node)) => cf(Ty::Node, code.clone(), env.ctx_foreign),
                Some(_) => return Err("pas d'axe depuis une valeur atomique".into()),
                None => return Err("pas d'élément de contexte".into()),
            },
            Some(x) => x,
        };
        let fo = src.foreign;
        match src.ty {
            Ty::Node => self.step_from(&src.code, ax, env, fo),
            Ty::Nodes => {
                let p = self.fresh("n");
                let step = self.step_from(&p, ax, env, fo)?;
                // Le cas courant (étape « enfant nommé ») passe par un adaptateur nommé du runtime plutôt
                // que par une fermeture : son type ne dépend que de celui de la source, donc il est
                // partagé entre tous les chemins de même forme au lieu d'être instancié à chaque fois.
                let prefix = format!("rt::children_coded({p}, ix, ");
                if step.ty == Ty::Nodes && step.code.starts_with(&prefix) && step.code.ends_with(')') && !step.code[prefix.len()..].contains(&p) {
                    let code = &step.code[prefix.len()..step.code.len() - 1];
                    return Ok(cf(Ty::Nodes, format!("rt::children_of({}, ix, {code})", src.code), fo));
                }
                Ok(cf(step.ty, format!("({}).flat_map(move |{p}| {})", src.code, step.code), fo))
            }
            Ty::Empty => Ok(c(Ty::Nodes, "std::iter::empty::<Node<'a, 'i>>()")),
            t => Err(format!("étape d'axe sur une valeur de type {t:?}")),
        }
    }

    fn step_from(&mut self, n: &str, ax: &ast::AxisStep, env: &Env, fo: bool) -> R {
        use ast::Axis as A;
        if ax.axis == A::Attribute {
            if !ax.predicates.is_empty() {
                return Err("prédicat sur un attribut".into());
            }
            return match &ax.node_test {
                ast::NodeTest::NameTest(ast::NameTest::Name(name)) => Ok(c(
                    Ty::Attrs,
                    format!("rt::attr_ns({n}, {:?}, {:?}).into_iter()", name.value.namespace(), name.value.local_name()),
                )),
                ast::NodeTest::NameTest(ast::NameTest::Star) | ast::NodeTest::KindTest(ast::KindTest::Any) => {
                    Ok(c(Ty::Attrs, format!("rt::attr_values({n})")))
                }
                _ => Err("test d'attribut non supporté".into()),
            };
        }
        let filter = node_filter(&ax.node_test)?;
        let base = match (&ax.axis, &filter) {
            // document externe : pas d'index de noms, tests par chaîne
            (A::Child, Filter::Name(ns, l)) if fo => format!("rt::children_iter({n}, {ns:?}, {l:?})"),
            (A::Child, Filter::Name(ns, l)) => format!("rt::children_coded({n}, ix, {})", name_code(ns, l)),
            (A::Child, Filter::Element) => format!("rt::child_elements({n})"),
            (A::Child, Filter::Text) => format!("rt::text_children({n})"),
            (A::Child, Filter::Any) => format!("{n}.children()"),
            (A::Child, f) => format!("{n}.children().filter(|x| {{ let x = *x; {} }})", f.cond_f("x", fo)),
            (A::Descendant, Filter::Name(ns, l)) if !fo => format!("rt::descendants_coded({n}, ix, {})", name_code(ns, l)),
            (axis, f) => {
                let it = match axis {
                    A::Self_ => format!("std::iter::once({n})"),
                    A::Parent => format!("{n}.parent().into_iter()"),
                    A::Ancestor => format!("{n}.ancestors().skip(1)"),
                    A::AncestorOrSelf => format!("{n}.ancestors()"),
                    A::Descendant => format!("{n}.descendants().skip(1)"),
                    A::DescendantOrSelf => format!("{n}.descendants()"),
                    A::FollowingSibling => format!("{n}.next_siblings().skip(1)"),
                    A::PrecedingSibling => format!("{n}.prev_siblings().skip(1)"),
                    A::Preceding => format!("rt::preceding({n})"),
                    A::Following => format!("rt::following({n})"),
                    other => return Err(format!("axe {other:?} non supporté")),
                };
                match f {
                    Filter::Any => it,
                    f => format!("{it}.filter(|x| {{ let x = *x; {} }})", f.cond_f("x", fo)),
                }
            }
        };
        let mut cur = cf(Ty::Nodes, base, fo);
        for p in &ax.predicates {
            cur = self.predicate(cur, &p.value, env)?;
        }
        Ok(cur)
    }

    fn predicate(&mut self, src: Code, pred: &ast::Expr, env: &Env) -> R {
        let fo = src.foreign;
        let src = match src.ty {
            Ty::Node => cf(Ty::Nodes, format!("std::iter::once({})", src.code), fo),
            Ty::Str => c(Ty::StrSeq, format!("std::iter::once({})", src.code)),
            Ty::Num => c(Ty::NumSeq, format!("std::iter::once({})", src.code)),
            _ => src,
        };
        // [3]
        if let Some(k) = int_literal(pred) {
            if k < 1 {
                return Ok(cf(src.ty, format!("({}).take(0)", src.code), fo));
            }
            return Ok(cf(src.ty, format!("({}).nth({}).into_iter()", src.code, k - 1), fo));
        }
        // [last()]
        if is_fn_call(pred, "last", 0) {
            return Ok(cf(src.ty, format!("({}).last().into_iter()", src.code), fo));
        }
        // `$seq[$i + 1]` : position calculée sans dépendre de l'item courant
        let mut no_ctx = env.clone();
        no_ctx.ctx = None;
        if let Ok(x) = self.expr(pred, &no_ctx) {
            if matches!(x.ty, Ty::Num | Ty::NumSeq) {
                return Ok(cf(src.ty, format!("rt::at({}, {})", src.code, to_num(&x)), fo));
            }
        }
        let p = self.fresh("p");
        let (pat, env2) = match src.ty {
            Ty::Nodes => (format!("&{p}"), env.with_ctx_f(&p, Ty::Node, fo)),
            Ty::Attrs => (format!("&{p}"), env.with_ctx(format!("Cow::<'a, str>::Borrowed({p})"), Ty::Str)),
            Ty::StrSeq => (p.clone(), env.with_ctx(format!("Cow::clone({p})"), Ty::Str)),
            Ty::NumSeq => (format!("&{p}"), env.with_ctx(&p, Ty::Num)),
            Ty::Empty => return Ok(src),
            t => return Err(format!("prédicat sur {t:?}")),
        };
        let x = self.expr(pred, &env2)?;
        if matches!(x.ty, Ty::Num | Ty::NumSeq) {
            return Err("prédicat positionnel dynamique non supporté".into());
        }
        Ok(cf(src.ty, format!("({}).filter(move |{pat}| {})", src.code, to_bool(&x)), fo))
    }

    /// Étape « primaire » : soit en tête de chemin, soit en mapping (`a/b/f(.)`).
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

    /// Évalue `f` pour chaque item de `cur` (contexte = l'item).
    fn map_over(&mut self, cur: Code, env: &Env, f: impl FnOnce(&mut Gen, &Env) -> R) -> R {
        let p = self.fresh("m");
        let fo = cur.foreign;
        match cur.ty {
            Ty::Node => {
                let r = f(self, &env.with_ctx_f(&p, Ty::Node, fo))?;
                Ok(c(r.ty, format!("{{ let {p} = {}; {} }}", cur.code, r.code)))
            }
            Ty::Str => {
                let r = f(self, &env.with_ctx(format!("Cow::clone(&{p})"), Ty::Str))?;
                if !r.ty.is_single() {
                    return Err("mapping depuis une chaîne vers une séquence".into());
                }
                Ok(c(r.ty, format!("{{ let {p} = {}; {} }}", cur.code, r.code)))
            }
            Ty::Nodes => {
                let r = f(self, &env.with_ctx_f(&p, Ty::Node, fo))?;
                if r.ty == Ty::Num {
                    // `a/xs:decimal(b)` : une valeur vide ne produit aucun item.
                    return Ok(c(Ty::NumSeq, format!("({}).filter_map(move |{p}| {}).map(Some)", cur.code, r.code)));
                }
                map_result(&cur.code, &p, r)
            }
            Ty::Attrs => {
                let r = f(self, &env.with_ctx(format!("Cow::<'a, str>::Borrowed({p})"), Ty::Str))?;
                map_result(&cur.code, &p, r)
            }
            Ty::StrSeq => {
                let r = f(self, &env.with_ctx(format!("Cow::clone({p})"), Ty::Str))?;
                let r = Code { code: format!("{{ let {p} = &{p}_v; {} }}", r.code), ..r };
                map_result(&cur.code, &format!("{p}_v"), r)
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
                Ok(cf(v.ty, v.access.clone(), v.foreign))
            }
            ast::PrimaryExpr::Expr(e) => self.expr_or_empty(&e.value, env),
            ast::PrimaryExpr::ContextItem => match &env.ctx {
                Some((code, ty)) => Ok(cf(*ty, code.clone(), env.ctx_foreign)),
                None => Err("pas d'élément de contexte".into()),
            },
            ast::PrimaryExpr::FunctionCall(f) => self.call(f, env),
            _ => Err("expression primaire non supportée (fonction inline, map, array...)".into()),
        }
    }

    // -----------------------------------------------------------------------
    // Fonctions
    // -----------------------------------------------------------------------

    fn arg(&mut self, f: &ast::FunctionCall, i: usize, env: &Env, to: ExpectedType) -> R {
        self.gen_as(&f.arguments[i].value, env, to)
    }

    fn ctx_or_arg(&mut self, f: &ast::FunctionCall, env: &Env, to: ExpectedType) -> R {
        if f.arguments.is_empty() {
            let (code, ty) = env.ctx.clone().ok_or("pas d'élément de contexte")?;
            self.coerce(c(ty, code), to)
        } else {
            self.arg(f, 0, env, to)
        }
    }

    /// Argument regex : doit être un littéral (ou une variable constante).
    fn regex_arg(&mut self, f: &ast::FunctionCall, i: usize, flags: Option<usize>, env: &Env) -> Result<String, String> {
        let pat = const_string(&f.arguments[i].value, env).ok_or("motif regex non constant")?;
        let flags = match flags {
            Some(j) if j < f.arguments.len() => const_string(&f.arguments[j].value, env).ok_or("flags regex non constants")?,
            _ => String::new(),
        };
        let mut rust_pat = String::new();
        let f: String = flags.chars().filter(|c| "ismx".contains(*c)).collect();
        if !f.is_empty() {
            rust_pat.push_str(&format!("(?{f})"));
        }
        rust_pat.push_str(&translate_regex(&pat)?);
        regex::Regex::new(&rust_pat).map_err(|e| format!("regex invalide pour la crate regex : {e}"))?;
        let name = format!("RE_{}", self.regexes.len());
        self.regexes.push((name.clone(), rust_pat.clone()));
        Ok(format!("rt::re(&{name}, {rust_pat:?})"))
    }

    /// `document('fichier.xml')` : le fichier est embarqué (include_str!) et parsé une fois.
    fn document(&mut self, f: &ast::FunctionCall, env: &Env) -> R {
        let file = const_string(&f.arguments[0].value, env).ok_or("document() : nom de fichier non constant")?;
        let path = self.base_dir.join(&file);
        let path = path.canonicalize().map_err(|e| format!("document('{file}') introuvable : {e}"))?;
        let path = path.to_string_lossy().to_string();
        let name = match self.docs.iter().find(|(_, p)| *p == path) {
            Some((n, _)) => n.clone(),
            None => {
                let n = format!("EXT_DOC_{}", self.docs.len());
                self.docs.push((n.clone(), path));
                n
            }
        };
        Ok(cf(Ty::Node, format!("{}().root()", name.to_lowercase()), true))
    }

    /// Conversion vers un type précis (paramètres / retours de xsl:function).
    pub fn coerce_ty(&mut self, x: Code, t: Ty) -> R {
        if x.ty == t {
            return Ok(x);
        }
        Ok(match t {
            Ty::Bool => c(t, to_bool(&x)),
            Ty::Str => c(t, to_str(&x)),
            Ty::Num => c(t, to_num(&x)),
            Ty::Nodes => cf(t, to_nodes(&x)?, x.foreign),
            Ty::StrSeq => c(t, to_str_iter(&x)),
            Ty::NumSeq => c(t, to_num_iter(&x)),
            Ty::Node => return Err("nœud unique attendu".into()),
            _ => return Err(format!("conversion vers {t:?} impossible")),
        })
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
            if let Some((_, rust, args, ret)) = NATIVE.iter().find(|(l, ..)| *l == local) {
                if args.len() != n {
                    return Err(format!("{local} : mauvais nombre d'arguments"));
                }
                let mut parts = vec![];
                for (i, a) in args.iter().enumerate() {
                    let x = self.arg(f, i, env, *a)?;
                    parts.push(if *a == E::String { format!("&{}", x.code) } else { x.code });
                }
                return Ok(c(*ret, format!("{rust}({})", parts.join(", "))));
            }
            if let Some(sig) = self.funcs.get(&(ns.to_string(), local.to_string())).cloned() {
                if sig.params.len() != n {
                    return Err(format!("{local} : mauvais nombre d'arguments"));
                }
                let mut parts = vec!["ix".to_string()];
                for (i, t) in sig.params.iter().enumerate() {
                    let x = self.single(&f.arguments[i].value, env)?;
                    parts.push(self.coerce_ty(x, *t)?.code);
                }
                return Ok(c(sig.ret, format!("{}({})", sig.rust_name, parts.join(", "))));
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
                    Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => format!("rt::count({})", x.code),
                    Ty::Empty => "Some(Decimal::ZERO)".into(),
                    Ty::Num => format!("Some(if ({}).is_some() {{ Decimal::ONE }} else {{ Decimal::ZERO }})", x.code),
                    _ => "Some(Decimal::ONE)".into(),
                })
            }
            ("sum", 1) | ("sum", 2) => {
                let x = self.single(&f.arguments[0].value, env)?;
                num(match x.ty {
                    Ty::Nodes => format!("rt::sum_nodes({})", x.code),
                    Ty::Empty => "Some(Decimal::ZERO)".into(),
                    _ => format!("rt::sum_opt({})", to_num_iter(&x)),
                })
            }
            ("round", 1) => num(format!("rt::round({})", self.arg(f, 0, env, E::Decimal)?.code)),
            ("round", 2) => num(format!(
                "rt::round_prec({}, {})",
                self.arg(f, 0, env, E::Decimal)?.code,
                self.arg(f, 1, env, E::Decimal)?.code
            )),
            ("abs", 1) | ("floor", 1) | ("ceiling", 1) => {
                num(format!("rt::{local}({})", self.arg(f, 0, env, E::Decimal)?.code))
            }
            ("number", 0) | ("number", 1) => num(self.ctx_or_arg(f, env, E::Decimal)?.code),
            ("string", 1) if is_number_call(&f.arguments[0].value) => {
                // number() ne renvoie jamais () : None signifie NaN ici.
                str_(format!("rt::num_to_str_nan({})", self.arg(f, 0, env, E::Decimal)?.code))
            }
            ("string", 0) | ("string", 1) => str_(self.ctx_or_arg(f, env, E::String)?.code),
            ("normalize-space", 0) | ("normalize-space", 1) => {
                str_(format!("rt::normalize_space_cow({})", self.ctx_or_arg(f, env, E::String)?.code))
            }
            ("string-length", 0) | ("string-length", 1) => {
                num(format!("rt::string_length(&{})", self.ctx_or_arg(f, env, E::String)?.code))
            }
            ("upper-case", 1) => str_(format!("rt::upper_case({})", self.arg(f, 0, env, E::String)?.code)),
            ("lower-case", 1) => str_(format!("rt::lower_case({})", self.arg(f, 0, env, E::String)?.code)),
            ("starts-with", 2) | ("ends-with", 2) | ("contains", 2) => {
                let m = match local {
                    "starts-with" => "starts_with",
                    "ends-with" => "ends_with",
                    _ => "contains",
                };
                let a = self.arg(f, 0, env, E::String)?.code;
                let b = self.arg(f, 1, env, E::String)?.code;
                bool_(format!("({a}).{m}(&*{b})"))
            }
            ("substring-after", 2) | ("substring-before", 2) => {
                let a = self.arg(f, 0, env, E::String)?.code;
                let b = self.arg(f, 1, env, E::String)?.code;
                str_(format!("rt::{}({a}, &{b})", local.replace('-', "_")))
            }
            ("substring", 2) | ("substring", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let start = self.arg(f, 1, env, E::Decimal)?.code;
                let len = if n == 3 { format!("Some({})", self.arg(f, 2, env, E::Decimal)?.code) } else { "None".into() };
                str_(format!("rt::substring({s}, {start}, {len})"))
            }
            ("translate", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let a = self.arg(f, 1, env, E::String)?.code;
                let b = self.arg(f, 2, env, E::String)?.code;
                str_(format!("rt::translate({s}, &{a}, &{b})"))
            }
            ("concat", _) if n >= 2 => {
                let mut parts = vec![];
                for i in 0..n {
                    parts.push(format!("&*{}", self.arg(f, i, env, E::String)?.code));
                }
                str_(format!("Cow::<'a, str>::Owned([{}].concat())", parts.join(", ")))
            }
            ("string-join", 1) | ("string-join", 2) => {
                let x = self.single(&f.arguments[0].value, env)?;
                let sep = if n == 2 { self.arg(f, 1, env, E::String)?.code } else { "Cow::<'a, str>::Borrowed(\"\")".into() };
                str_(format!("rt::string_join({}, &{sep})", to_str_iter(&x)))
            }
            ("matches", 2) | ("matches", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(2), env)?;
                bool_(format!("{re}.is_match(&{s})"))
            }
            ("replace", 3) | ("replace", 4) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(3), env)?;
                let rep = const_string(&f.arguments[2].value, env).ok_or("remplacement non constant")?;
                str_(format!("rt::replace({s}, {re}, {rep:?})"))
            }
            ("tokenize", 2) | ("tokenize", 3) => {
                let s = self.arg(f, 0, env, E::String)?.code;
                let re = self.regex_arg(f, 1, Some(2), env)?;
                Ok(c(Ty::StrSeq, format!("rt::tokenize({s}, {re})")))
            }
            ("string-to-codepoints", 1) => {
                Ok(c(Ty::NumSeq, format!("rt::codepoints(&{})", self.arg(f, 0, env, E::String)?.code)))
            }
            ("codepoints-to-string", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                str_(format!("rt::codepoints_to_string({})", to_num_iter(&x)))
            }
            ("distinct-values", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                Ok(c(Ty::StrSeq, format!("rt::distinct({})", to_str_iter(&x))))
            }
            ("reverse", 1) => {
                let x = self.single(&f.arguments[0].value, env)?;
                match x.ty {
                    Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => Ok(c(x.ty, format!("rt::reverse({})", x.code))),
                    _ => Ok(x),
                }
            }
            ("format-integer", 2) => {
                let x = self.arg(f, 0, env, E::Decimal)?.code;
                let pic = const_string(&f.arguments[1].value, env).ok_or("image non constante")?;
                if !pic.chars().all(|c| c.is_ascii_digit()) {
                    return Err(format!("format-integer: image '{pic}' non supportée"));
                }
                str_(format!("rt::format_integer({x}, {pic:?})"))
            }
            ("local-name", _) | ("name", _) if n <= 1 => {
                let node = self.ctx_or_arg_node(f, env)?;
                let fname = if local == "name" { "rt::qname" } else { "rt::local_name" };
                str_(format!("({node}).map({fname}).unwrap_or(Cow::Borrowed(\"\"))"))
            }
            ("document", 1) | ("doc", 1) => self.document(f, env),
            ("root", 0) | ("root", 1) => {
                // `/` est transformé par le parseur en fn:root(self::node())
                match &env.ctx {
                    Some((code, Ty::Node)) => Ok(cf(Ty::Node, format!("({code}).document().root()"), env.ctx_foreign)),
                    _ => Err("'/' sans nœud de contexte".into()),
                }
            }
            _ => Err(format!("fonction {local}#{n} non supportée")),
        }
    }

    /// Pour local-name()/name() : renvoie une expression `Option<Node>`.
    fn ctx_or_arg_node(&mut self, f: &ast::FunctionCall, env: &Env) -> Result<String, String> {
        if f.arguments.is_empty() {
            match &env.ctx {
                Some((code, Ty::Node)) => Ok(format!("Some({code})")),
                _ => Err("local-name() sans nœud de contexte".into()),
            }
        } else {
            let x = self.single(&f.arguments[0].value, env)?;
            match x.ty {
                Ty::Node => Ok(format!("Some({})", x.code)),
                Ty::Nodes => Ok(format!("({}).next()", x.code)),
                Ty::Empty => Ok("None::<Node<'a, 'i>>".into()),
                t => Err(format!("local-name() sur {t:?}")),
            }
        }
    }
}

// ---------------------------------------------------------------------------
// Helpers de génération
// ---------------------------------------------------------------------------

thread_local! {
    /// Noms qualifiés utilisés par le module en cours -> code entier (index + 1).
    static NAMES: RefCell<Vec<(String, String)>> = const { RefCell::new(Vec::new()) };
}

/// Code entier d'un nom qualifié (comparaison `u16` au lieu de deux `memcmp`).
pub fn name_code(ns: &str, local: &str) -> u16 {
    NAMES.with(|n| {
        let mut n = n.borrow_mut();
        let pos = n.iter().position(|(a, b)| a == ns && b == local).unwrap_or_else(|| {
            n.push((ns.to_string(), local.to_string()));
            n.len() - 1
        });
        (pos + 1) as u16
    })
}

/// Récupère (et réinitialise) la table des noms du module.
pub fn take_names() -> Vec<(String, String)> {
    NAMES.with(|n| std::mem::take(&mut *n.borrow_mut()))
}

pub enum Filter {
    Any,
    Element,
    Text,
    Name(String, String),
    /// `cbc:*`
    Ns(String),
    /// `*:local`
    Local(String),
}

impl Filter {
    /// Condition Rust sur le nœud `n` (sauf `Any`).
    /// Condition sur un nœud éventuellement issu d'un document externe (sans index).
    pub fn cond_f(&self, n: &str, foreign: bool) -> String {
        match self {
            Filter::Name(ns, l) if foreign => format!("rt::is({n}, {ns:?}, {l:?})"),
            f => f.cond(n),
        }
    }

    pub fn cond(&self, n: &str) -> String {
        match self {
            Filter::Any => "true".into(),
            Filter::Element => format!("{n}.is_element()"),
            Filter::Text => format!("{n}.is_text()"),
            Filter::Name(ns, l) => format!("(nc[{n}.id().get() as usize] == {})", name_code(ns, l)),
            Filter::Ns(ns) => format!("({n}.is_element() && {n}.tag_name().namespace().unwrap_or(\"\") == {ns:?})"),
            Filter::Local(l) => format!("({n}.is_element() && {n}.tag_name().name() == {l:?})"),
        }
    }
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
    matches!(primary_of(single_of(e).unwrap_or(&ast::ExprSingle::Path(ast::PathExpr { steps: vec![] }))),
        Some(ast::PrimaryExpr::FunctionCall(f)) if f.name.value.local_name() == name && f.arguments.len() == arity)
}

fn is_number_call(e: &ast::ExprSingle) -> bool {
    matches!(primary_of(e), Some(ast::PrimaryExpr::FunctionCall(f)) if f.name.value.local_name() == "number")
}

pub fn is_positional(e: &ast::Expr) -> bool {
    int_literal(e).is_some() || is_fn_call(e, "last", 0)
}

/// Valeur d'un littéral chaîne ou d'une variable constante.
fn const_string(e: &ast::ExprSingle, env: &Env) -> Option<String> {
    match primary_of(e)? {
        ast::PrimaryExpr::Literal(ast::Literal::String(s)) => Some(s.clone()),
        ast::PrimaryExpr::VarRef(n) => env.vars.get(n.local_name())?.const_str.clone(),
        ast::PrimaryExpr::Expr(e) => const_string(single_of(e.value.as_ref()?)?, env),
        _ => None,
    }
}

/// Si l'expression est un simple littéral chaîne, renvoie sa valeur.
pub fn literal_string(x: &ast::XPath) -> Option<String> {
    const_string(single_of(&x.0.value)?, &Env::default())
}

/// Traduction minimale d'une regex XML Schema vers la syntaxe de la crate `regex`.
fn translate_regex(p: &str) -> Result<String, String> {
    if p.contains("-[") {
        return Err("soustraction de classes de caractères non supportée".into());
    }
    if p.contains("\\i") || p.contains("\\c") || p.contains("\\I") || p.contains("\\C") {
        return Err("classes \\i / \\c non supportées".into());
    }
    Ok(p.to_string())
}

fn literal(l: &ast::Literal) -> R {
    Ok(match l {
        ast::Literal::String(s) => c(Ty::Str, format!("Cow::<'a, str>::Borrowed({s:?})")),
        ast::Literal::Integer(i) => {
            let v: i64 = i.to_string().parse().map_err(|_| "entier trop grand")?;
            c(Ty::Num, format!("Some(Decimal::from({v}i64))"))
        }
        ast::Literal::Decimal(d) => {
            c(Ty::Num, format!("Some(Decimal::from_i128_with_scale({}, {}))", d.mantissa(), d.scale()))
        }
        ast::Literal::Double(f) => {
            let d = rust_decimal::Decimal::from_f64_retain(f.0).ok_or("double non représentable")?;
            c(Ty::Num, format!("Some(Decimal::from_i128_with_scale({}, {}))", d.mantissa(), d.scale()))
        }
    })
}

/// Liaison d'une variable locale ; renvoie (instructions, expression d'accès).
pub fn bind_local(name: &str, v: &Code) -> (String, String) {
    match v.ty {
        Ty::Node | Ty::Num | Ty::Bool => (format!("let {name} = {};", v.code), name.to_string()),
        Ty::Empty => (String::new(), "()".to_string()),
        _ => (format!("let {name}_val = {}; let {name} = &{name}_val;", v.code), format!("{name}.clone()")),
    }
}

/// `iter.map(|p| body)` selon le type du corps.
fn map_result(iter: &str, p: &str, body: Code) -> R {
    Ok(match body.ty {
        Ty::Node => c(Ty::Nodes, format!("({iter}).map(move |{p}| {})", body.code)),
        Ty::Str => c(Ty::StrSeq, format!("({iter}).map(move |{p}| {})", body.code)),
        Ty::Num => c(Ty::NumSeq, format!("({iter}).map(move |{p}| {})", body.code)),
        Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => {
            c(body.ty, format!("({iter}).flat_map(move |{p}| {})", body.code))
        }
        Ty::Empty => c(Ty::Empty, "()"),
        // `a/(b = 'x')` n'apparaît qu'en position booléenne (prédicats) : sa valeur
        // booléenne effective vaut celle de l'unique item -> `any`.
        Ty::Bool => c(Ty::Bool, format!("({iter}).any(move |{p}| {})", body.code)),
    })
}

fn sequence(parts: Vec<Code>) -> R {
    let parts: Vec<Code> = parts.into_iter().filter(|p| p.ty != Ty::Empty).collect();
    if parts.is_empty() {
        return Ok(c(Ty::Empty, "()"));
    }
    if parts.len() == 1 {
        return Ok(parts.into_iter().next().unwrap());
    }
    let all = |f: &dyn Fn(Ty) -> bool| parts.iter().all(|p| f(p.ty));
    if all(&|t| t == Ty::Str) {
        let items: Vec<_> = parts.iter().map(|p| p.code.clone()).collect();
        return Ok(c(Ty::StrSeq, format!("[{}].into_iter()", items.join(", "))));
    }
    if all(&|t| t == Ty::Num) {
        let items: Vec<_> = parts.iter().map(|p| p.code.clone()).collect();
        return Ok(c(Ty::NumSeq, format!("[{}].into_iter()", items.join(", "))));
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
        code = format!("({code}).chain({})", conv(p)?);
    }
    Ok(c(ty, code))
}

/// Unifie les types des deux branches d'un `if`.
fn unify(a: Code, b: Code) -> Result<(Code, Code), String> {
    if a.ty == b.ty {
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
            Ty::Nodes => c(t, to_nodes(x)?),
            Ty::StrSeq => c(t, to_str_iter(x)),
            Ty::NumSeq => c(t, to_num_iter(x)),
            Ty::Num => c(t, to_num(x)),
            Ty::Str => c(t, to_str(x)),
            Ty::Bool => c(t, to_bool(x)),
            _ => unreachable!(),
        })
    };
    // une branche vide
    if a.ty == Ty::Empty || b.ty == Ty::Empty {
        let other = if a.ty == Ty::Empty { b.ty } else { a.ty };
        let t = match other {
            Ty::Num | Ty::Str | Ty::Bool => other,
            _ => seq_of(other).unwrap_or(Ty::Nodes),
        };
        return Ok((lift(&a, t)?, lift(&b, t)?));
    }
    let both_scalar = a.ty.is_single() && b.ty.is_single();
    let t = if both_scalar {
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
        Ty::Nodes | Ty::Attrs | Ty::StrSeq | Ty::NumSeq => format!("({}).next().is_some()", x.code),
        Ty::Num => format!("({}).is_some()", x.code),
        Ty::Empty => "false".into(),
        _ => "true".into(),
    }
}

/// Comparaison générale XPath (existentielle sur les séquences).
fn compare(l: &Code, r: &Code, op: &str) -> R {
    if l.ty == Ty::Empty || r.ty == Ty::Empty {
        return Ok(c(Ty::Bool, "false"));
    }
    let numeric = |t: Ty| matches!(t, Ty::Num | Ty::NumSeq);
    let (to_scalar, to_iter, f): (fn(&Code) -> String, fn(&Code) -> String, &str) =
        if numeric(l.ty) || numeric(r.ty) {
            (to_num, to_num_iter, "rt::cmp_num")
        } else if l.ty == Ty::Bool || r.ty == Ty::Bool {
            (to_opt_bool, to_bool_iter, "rt::cmp_bool")
        } else {
            (to_str, to_str_iter, "rt::cmp_str")
        };
    let by_ref = f == "rt::cmp_str";
    let rf = |s: &str| if by_ref { format!("&{s}") } else { s.to_string() };
    let op = format!("rt::Op::{op}");
    let code = match (l.ty.is_single(), r.ty.is_single()) {
        (true, true) => format!("{f}({}, {}, {op})", rf(&format!("({})", to_scalar(l))), rf(&format!("({})", to_scalar(r)))),
        (false, true) => format!(
            "{{ let rv = {}; ({}).any(|lv| {f}({}, {}, {op})) }}",
            to_scalar(r),
            to_iter(l),
            rf("lv"),
            rf("rv")
        ),
        (true, false) => format!(
            "{{ let lv = {}; ({}).any(|rv| {f}({}, {}, {op})) }}",
            to_scalar(l),
            to_iter(r),
            rf("lv"),
            rf("rv")
        ),
        (false, false) => format!(
            "{{ let rs = {}; ({}).any(|lv| rs.clone().any(|rv| {f}({}, {}, {op}))) }}",
            to_iter(r),
            to_iter(l),
            rf("lv"),
            rf("rv")
        ),
    };
    Ok(c(Ty::Bool, code))
}

pub fn to_bool(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Bool => v.clone(),
        Ty::Node => "true".into(),
        Ty::Nodes | Ty::Attrs => format!("({v}).next().is_some()"),
        Ty::Str => format!("!({v}).is_empty()"),
        Ty::Num => format!("rt::num_ebv({v})"),
        Ty::StrSeq => format!("rt::ebv_strs({v})"),
        Ty::NumSeq => format!("rt::ebv_nums({v})"),
        Ty::Empty => "false".into(),
    }
}

pub fn to_str(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Str => v.clone(),
        Ty::Node => format!("rt::string_value({v})"),
        Ty::Nodes => format!("rt::first_string({v})"),
        Ty::Attrs => format!("Cow::<'a, str>::Borrowed(({v}).next().unwrap_or(\"\"))"),
        Ty::Num => format!("rt::num_to_str({v})"),
        Ty::Bool => format!("Cow::<'a, str>::Borrowed(if {v} {{ \"true\" }} else {{ \"false\" }})"),
        Ty::StrSeq => format!("({v}).next().unwrap_or(Cow::Borrowed(\"\"))"),
        Ty::NumSeq => format!("rt::num_to_str(({v}).next().flatten())"),
        Ty::Empty => "Cow::<'a, str>::Borrowed(\"\")".into(),
    }
}

pub fn to_num(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Num => v.clone(),
        Ty::Node => format!("rt::node_dec({v})"),
        Ty::Nodes => format!("({v}).next().and_then(rt::node_dec)"),
        Ty::Attrs => format!("({v}).next().and_then(rt::parse_dec)"),
        Ty::Str => format!("rt::parse_dec(&{v})"),
        Ty::Bool => format!("Some(if {v} {{ Decimal::ONE }} else {{ Decimal::ZERO }})"),
        Ty::StrSeq => format!("({v}).next().and_then(|s| rt::parse_dec(&s))"),
        Ty::NumSeq => format!("({v}).next().flatten()"),
        Ty::Empty => "None::<Decimal>".into(),
    }
}

fn to_opt_bool(x: &Code) -> String {
    match x.ty {
        Ty::Bool => format!("Some({})", x.code),
        Ty::Num => format!("Some({})", to_bool(x)),
        _ => format!("rt::untyped_bool(&{})", to_str(x)),
    }
}

pub fn to_nodes(x: &Code) -> Result<String, String> {
    Ok(match x.ty {
        Ty::Nodes => x.code.clone(),
        Ty::Node => format!("std::iter::once({})", x.code),
        Ty::Empty => "std::iter::empty::<Node<'a, 'i>>()".into(),
        t => return Err(format!("séquence de nœuds attendue, trouvé {t:?}")),
    })
}

pub fn to_str_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::StrSeq => v.clone(),
        Ty::Nodes => format!("({v}).map(rt::string_value)"),
        Ty::Attrs => format!("({v}).map(Cow::<'a, str>::Borrowed)"),
        Ty::NumSeq => format!("({v}).map(rt::num_to_str)"),
        Ty::Empty => "std::iter::empty::<Cow<'a, str>>()".into(),
        _ => format!("std::iter::once({})", to_str(x)),
    }
}

pub fn to_num_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::NumSeq => v.clone(),
        Ty::Nodes => format!("({v}).map(rt::node_dec)"),
        Ty::Attrs => format!("({v}).map(rt::parse_dec)"),
        Ty::StrSeq => format!("({v}).map(|s| rt::parse_dec(&s))"),
        Ty::Empty => "std::iter::empty::<Option<Decimal>>()".into(),
        // un nombre « vide » (None) est une séquence vide, pas un item
        Ty::Num => format!("({v}).into_iter().map(Some)"),
        _ => format!("std::iter::once({})", to_num(x)),
    }
}

fn to_bool_iter(x: &Code) -> String {
    let v = &x.code;
    match x.ty {
        Ty::Nodes => format!("({v}).map(|n| rt::untyped_bool(&rt::string_value(n)))"),
        Ty::Attrs => format!("({v}).map(rt::untyped_bool)"),
        Ty::StrSeq => format!("({v}).map(|s| rt::untyped_bool(&s))"),
        Ty::NumSeq => format!("({v}).map(|d| Some(rt::num_ebv(d)))"),
        Ty::Empty => "std::iter::empty::<Option<bool>>()".into(),
        _ => format!("std::iter::once({})", to_opt_bool(x)),
    }
}
