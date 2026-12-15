//! Lecture d'un fichier Schematron (ISO) en un petit modèle en mémoire.

const SCH_NS: &str = "http://purl.oclc.org/dsdl/schematron";

#[derive(Debug, Clone)]
pub struct Let {
    pub name: String,
    /// `None` quand la valeur est donnée en contenu XSLT (non supporté).
    pub value: Option<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CheckKind {
    Assert,
    Report,
}

#[derive(Debug, Clone)]
pub struct Check {
    pub kind: CheckKind,
    pub id: String,
    pub flag: String,
    pub test: String,
    pub message: String,
}

#[derive(Debug, Clone)]
pub struct Rule {
    pub context: String,
    pub lets: Vec<Let>,
    pub checks: Vec<Check>,
}

#[derive(Debug, Clone)]
pub struct Pattern {
    pub id: String,
    pub lets: Vec<Let>,
    pub rules: Vec<Rule>,
}

/// Instruction du corps d'une `xsl:function` (sous-ensemble utilisé par les Schematron).
#[allow(dead_code)]
#[derive(Debug, Clone)]
pub enum FnItem {
    /// `<xsl:variable name select as>` ; `select` absent = contenu texte littéral.
    Variable { name: String, select: Option<String>, text: String, as_: Option<String> },
    /// `<xsl:sequence select>`
    Sequence(String),
    /// `<xsl:choose>` : (test, corps) pour chaque `when`, puis `otherwise`.
    Choose(Vec<(String, Vec<FnItem>)>, Vec<FnItem>),
    /// `<xsl:if test>` (renvoie le corps si vrai, sinon la séquence vide)
    If(String, Vec<FnItem>),
}

#[allow(dead_code)]
#[derive(Debug, Clone)]
pub struct XslFunction {
    pub name: String,
    pub as_: Option<String>,
    pub params: Vec<(String, Option<String>)>,
    pub body: Vec<FnItem>,
}

#[derive(Debug, Clone, Default)]
pub struct Schema {
    pub namespaces: Vec<(String, String)>,
    pub lets: Vec<Let>,
    pub patterns: Vec<Pattern>,
    /// `xsl:function` déclarées au niveau du schéma
    #[allow(dead_code)]
    pub functions: Vec<XslFunction>,
}

const XSL_NS: &str = "http://www.w3.org/1999/XSL/Transform";

fn is_xsl(n: &roxmltree::Node, local: &str) -> bool {
    n.is_element() && n.tag_name().name() == local && n.tag_name().namespace() == Some(XSL_NS)
}

fn fn_items(parent: roxmltree::Node) -> Result<Vec<FnItem>, String> {
    let mut out = vec![];
    for c in parent.children().filter(|c| c.is_element()) {
        if is_xsl(&c, "variable") {
            out.push(FnItem::Variable {
                name: c.attribute("name").unwrap_or_default().to_string(),
                select: c.attribute("select").map(str::to_string),
                text: c.text().unwrap_or("").to_string(),
                as_: c.attribute("as").map(str::to_string),
            });
            // une variable dont la valeur est calculée par des instructions XSLT imbriquées
            if c.attribute("select").is_none() && c.children().any(|x| x.is_element()) {
                if let Some(FnItem::Variable { select, .. }) = out.last_mut() {
                    let inner = c.children().find(|x| x.is_element()).unwrap();
                    if is_xsl(&inner, "sequence") || is_xsl(&inner, "value-of") {
                        *select = inner.attribute("select").map(str::to_string);
                    } else {
                        return Err(format!("variable {} : contenu XSLT non supporté", c.attribute("name").unwrap_or("")));
                    }
                }
            }
        } else if is_xsl(&c, "sequence") || is_xsl(&c, "value-of") {
            out.push(FnItem::Sequence(c.attribute("select").unwrap_or("()").to_string()));
        } else if is_xsl(&c, "choose") {
            let mut whens = vec![];
            let mut other = vec![];
            for w in c.children().filter(|w| w.is_element()) {
                if is_xsl(&w, "when") {
                    whens.push((w.attribute("test").unwrap_or("false()").to_string(), fn_items(w)?));
                } else if is_xsl(&w, "otherwise") {
                    other = fn_items(w)?;
                }
            }
            out.push(FnItem::Choose(whens, other));
        } else if is_xsl(&c, "if") {
            out.push(FnItem::If(c.attribute("test").unwrap_or("false()").to_string(), fn_items(c)?));
        } else if is_xsl(&c, "param") {
            // traité par l'appelant
        } else {
            return Err(format!("instruction <{}> non supportée dans xsl:function", c.tag_name().name()));
        }
    }
    Ok(out)
}

fn is_sch(n: &roxmltree::Node, local: &str) -> bool {
    n.is_element() && n.tag_name().name() == local && n.tag_name().namespace() == Some(SCH_NS)
}

fn parse_let(n: roxmltree::Node) -> Let {
    Let {
        name: n.attribute("name").unwrap_or_default().to_string(),
        value: n.attribute("value").map(str::to_string),
    }
}

fn message(n: roxmltree::Node) -> String {
    let mut s = String::new();
    for d in n.descendants() {
        if d.is_text() {
            s.push_str(d.text().unwrap_or(""));
        } else if d.is_element() && d.tag_name().name() == "value-of" {
            s.push_str(&format!("{{{}}}", d.attribute("select").unwrap_or("")));
        } else if d.is_element() && d.tag_name().name() == "name" {
            s.push_str("{name()}");
        }
    }
    s.split_whitespace().collect::<Vec<_>>().join(" ")
}

pub fn parse(src: &str) -> Result<Schema, String> {
    let doc = roxmltree::Document::parse(src).map_err(|e| e.to_string())?;
    let root = doc.root_element();
    if !is_sch(&root, "schema") {
        return Err("l'élément racine n'est pas sch:schema".into());
    }
    let mut schema = Schema::default();
    // namespaces déclarés sur la racine (ex. xmlns:custom pour les xsl:function)
    for ns in root.namespaces() {
        if let Some(p) = ns.name() {
            if p != "xml" && p != "xsl" {
                schema.namespaces.push((p.to_string(), ns.uri().to_string()));
            }
        }
    }
    for (pi, child) in root.children().enumerate() {
        if is_xsl(&child, "function") {
            match fn_items(child) {
                Ok(body) => schema.functions.push(XslFunction {
                    name: child.attribute("name").unwrap_or_default().to_string(),
                    as_: child.attribute("as").map(str::to_string),
                    params: child
                        .children()
                        .filter(|p| is_xsl(p, "param"))
                        .map(|p| (p.attribute("name").unwrap_or_default().to_string(), p.attribute("as").map(str::to_string)))
                        .collect(),
                    body,
                }),
                Err(_) => {} // la fonction restera inconnue : les règles qui l'utilisent passeront en fallback
            }
            continue;
        }
        if is_sch(&child, "ns") {
            schema.namespaces.push((
                child.attribute("prefix").unwrap_or_default().to_string(),
                child.attribute("uri").unwrap_or_default().to_string(),
            ));
        } else if is_sch(&child, "let") {
            schema.lets.push(parse_let(child));
        } else if is_sch(&child, "pattern") {
            if child.attribute("abstract") == Some("true") || child.attribute("is-a").is_some() {
                // Les patterns abstraits doivent être pré-traités (cf. *-preprocessed.sch).
                continue;
            }
            let mut p = Pattern {
                id: child.attribute("id").map(str::to_string).unwrap_or_else(|| format!("pattern{pi}")),
                lets: vec![],
                rules: vec![],
            };
            for r in child.children() {
                if is_sch(&r, "let") {
                    p.lets.push(parse_let(r));
                } else if is_sch(&r, "rule") {
                    if r.attribute("abstract") == Some("true") {
                        continue;
                    }
                    let mut rule = Rule {
                        context: r.attribute("context").unwrap_or_default().to_string(),
                        lets: vec![],
                        checks: vec![],
                    };
                    for c in r.children() {
                        if is_sch(&c, "let") {
                            rule.lets.push(parse_let(c));
                        } else if is_sch(&c, "assert") || is_sch(&c, "report") {
                            rule.checks.push(Check {
                                kind: if is_sch(&c, "assert") { CheckKind::Assert } else { CheckKind::Report },
                                id: c.attribute("id").unwrap_or_default().to_string(),
                                flag: c.attribute("flag").or(c.attribute("role")).unwrap_or("error").to_string(),
                                test: c.attribute("test").unwrap_or_default().to_string(),
                                message: message(c),
                            });
                        }
                    }
                    p.rules.push(rule);
                }
            }
            schema.patterns.push(p);
        }
    }
    Ok(schema)
}
