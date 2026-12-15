//! Helpers exécutés au runtime par le code généré.
//!
//! Tout est pensé pour éviter les allocations : les chaînes sont des `&'a str`
//! empruntées au document (`roxmltree` est zero-copy) ou des `Cow<'a, str>` qui
//! ne deviennent `Owned` que si une fonction XPath doit réellement construire
//! une nouvelle chaîne (`concat`, `upper-case` sur du texte minuscule, ...).
//!
//! Conventions de typage utilisées par le transpileur :
//! - nombre XPath  -> `Option<Decimal>` (`None` = séquence vide / NaN / cast impossible)
//! - chaîne        -> `Cow<'a, str>`
//! - nœuds         -> itérateur `Clone` de `Node<'a, 'i>`
//! - attributs     -> itérateur `Clone` de `&'a str`

use std::borrow::Cow;
use std::sync::OnceLock;

use regex::Regex;
use roxmltree::Node;
pub use rust_decimal::Decimal;
use rust_decimal::prelude::*;

/// Erreur de validation (équivalent d'un `failed-assert` / `successful-report` SVRL).
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ValidationError {
    pub id: &'static str,
    pub flag: &'static str,
    pub message: &'static str,
    /// Chemin XPath du nœud de contexte, calculé seulement quand la règle échoue.
    pub location: String,
}

impl ValidationError {
    #[cold]
    #[inline(never)]
    pub fn new(id: &'static str, flag: &'static str, message: &'static str, node: Node) -> Self {
        Self {
            id,
            flag,
            message,
            location: location(node),
        }
    }

    pub fn is_fatal(&self) -> bool {
        self.flag == "fatal" || self.flag == "error"
    }
}

/// Une assertion que le transpileur n'a pas su traduire (voir `cargo:warning`).
#[derive(Debug, Clone, Copy)]
pub struct Unsupported {
    pub id: &'static str,
    pub what: &'static str,
    pub expr: &'static str,
    pub reason: &'static str,
}

// ---------------------------------------------------------------------------
// Navigation
// ---------------------------------------------------------------------------

/// Le nœud est-il un élément `{ns}local` ?
#[inline(always)]
pub fn is(n: Node, ns: &str, local: &str) -> bool {
    if !n.is_element() {
        return false;
    }
    let t = n.tag_name();
    t.name() == local && t.namespace().unwrap_or("") == ns
}

/// Premier enfant `{ns}local`.
#[inline(always)]
pub fn child<'a, 'i: 'a>(
    n: Node<'a, 'i>,
    ns: &'static str,
    local: &'static str,
) -> Option<Node<'a, 'i>> {
    n.children().find(|c| is(*c, ns, local))
}

/// Tous les enfants `{ns}local` (itérateur paresseux, clonable, sans allocation).
#[inline(always)]
pub fn children_iter<'a, 'i: 'a>(
    n: Node<'a, 'i>,
    ns: &'static str,
    local: &'static str,
) -> impl Iterator<Item = Node<'a, 'i>> + Clone {
    n.children().filter(move |c| is(*c, ns, local))
}

/// Hasher minimal (type FxHash) pour des clés `u64` déjà bien réparties.
#[derive(Default, Clone, Copy)]
pub struct FxHasher(u64);
impl std::hash::Hasher for FxHasher {
    #[inline(always)]
    fn finish(&self) -> u64 {
        self.0
    }
    #[inline(always)]
    fn write(&mut self, bytes: &[u8]) {
        for &b in bytes {
            self.write_u64(b as u64);
        }
    }
    #[inline(always)]
    fn write_u64(&mut self, x: u64) {
        self.0 = (self.0.rotate_left(5) ^ x).wrapping_mul(0x51_7c_c1_b7_27_22_0a_95);
    }
}

/// Index construit une fois par document :
/// - `codes[id]` : code entier du nom de chaque nœud (comme les « name codes » de Saxon),
/// - `(parent, code) -> premier enfant` et `next_same[id]` (frère suivant de même nom),
///   pour qu'une étape `child::cbc:X` coûte une sonde de hash au lieu d'un parcours
///   de tous les enfants (crucial pour les ~700 règles UBL-CR sur l'élément racine).
pub struct DocIndex {
    pub codes: Vec<u16>,
    next_same: Vec<u32>,
    first: std::collections::HashMap<u64, (u32, u32), std::hash::BuildHasherDefault<FxHasher>>,
    /// premier élément du document portant un code donné, puis chaînage en ordre du document
    first_doc: Vec<u32>,
    next_doc: Vec<u32>,
    /// dernier id du sous-arbre de chaque nœud (les descendants ont des ids contigus)
    end: Vec<u32>,
}

/// Ce que les fonctions de règle partagées entre jeux de règles ont besoin de connaître du document.
#[derive(Clone, Copy)]
pub struct Base<'a, 'i: 'a> {
    pub root: Node<'a, 'i>,
    pub index: &'a DocIndex,
}

impl DocIndex {
    pub fn new(doc: &roxmltree::Document, f: fn(&str, &str) -> u16) -> Self {
        let n = doc.root().descendants().count();
        let mut codes = vec![0u16; n];
        let mut next_same = vec![0u32; n];
        let mut first: std::collections::HashMap<u64, (u32, u32), _> =
            std::collections::HashMap::with_capacity_and_hasher(n, Default::default());
        let mut first_doc: Vec<u32> = Vec::new();
        let mut last_doc: Vec<u32> = Vec::new();
        let mut next_doc = vec![0u32; n];
        let mut end: Vec<u32> = (0..n as u32).collect();
        let mut parents = vec![0u32; n];
        for node in doc.root().descendants() {
            if let Some(p) = node.parent() {
                parents[node.id().get() as usize] = p.id().get();
            }
            if !node.is_element() {
                continue;
            }
            let t = node.tag_name();
            let code = f(t.namespace().unwrap_or(""), t.name());
            let id = node.id().get();
            codes[id as usize] = code;
            if code == 0 {
                continue;
            }
            if first_doc.len() <= code as usize {
                first_doc.resize(code as usize + 1, 0);
                last_doc.resize(code as usize + 1, 0);
            }
            if first_doc[code as usize] == 0 {
                first_doc[code as usize] = id;
            } else {
                next_doc[last_doc[code as usize] as usize] = id;
            }
            last_doc[code as usize] = id;
            if let Some(p) = node.parent() {
                let key = ((p.id().get() as u64) << 16) | code as u64;
                match first.get_mut(&key) {
                    Some((_, last)) => {
                        next_same[*last as usize] = id;
                        *last = id;
                    }
                    None => {
                        first.insert(key, (id, id));
                    }
                }
            }
        }
        for id in (1..n).rev() {
            let p = parents[id] as usize;
            if end[id] > end[p] {
                end[p] = end[id];
            }
        }
        DocIndex {
            codes,
            next_same,
            first,
            first_doc,
            next_doc,
            end,
        }
    }
}

/// Descendants (stricts) de `n` portant le code `code`, via le chaînage global.
#[derive(Clone)]
pub struct DescCoded<'a, 'i: 'a> {
    doc: &'a roxmltree::Document<'i>,
    next_doc: &'a [u32],
    cur: u32,
    end: u32,
}

impl<'a, 'i: 'a> Iterator for DescCoded<'a, 'i> {
    type Item = Node<'a, 'i>;
    #[inline(always)]
    fn next(&mut self) -> Option<Node<'a, 'i>> {
        if self.cur == 0 || self.cur > self.end {
            return None;
        }
        let id = self.cur;
        self.cur = self.next_doc[id as usize];
        self.doc.get_node(roxmltree::NodeId::new(id))
    }
}

#[inline]
pub fn descendants_coded<'a, 'i: 'a>(
    n: Node<'a, 'i>,
    ix: &'a DocIndex,
    code: u16,
) -> DescCoded<'a, 'i> {
    let start = n.id().get();
    let mut cur = ix.first_doc.get(code as usize).copied().unwrap_or(0);
    while cur != 0 && cur <= start {
        cur = ix.next_doc[cur as usize];
    }
    DescCoded {
        doc: n.document(),
        next_doc: &ix.next_doc,
        cur,
        end: ix.end[start as usize],
    }
}

/// Itérateur sur les enfants de même code (zéro allocation, clonable).
#[derive(Clone)]
pub struct SameName<'a, 'i: 'a> {
    doc: &'a roxmltree::Document<'i>,
    next_same: &'a [u32],
    cur: u32,
}

impl<'a, 'i: 'a> Iterator for SameName<'a, 'i> {
    type Item = Node<'a, 'i>;
    #[inline(always)]
    fn next(&mut self) -> Option<Node<'a, 'i>> {
        if self.cur == 0 {
            return None;
        }
        let id = self.cur;
        self.cur = self.next_same[id as usize];
        self.doc.get_node(roxmltree::NodeId::new(id))
    }
}

/// Enfants `{ns}local` via l'index (code calculé à la compilation).
#[inline(always)]
pub fn children_coded<'a, 'i: 'a>(
    n: Node<'a, 'i>,
    ix: &'a DocIndex,
    code: u16,
) -> SameName<'a, 'i> {
    let key = ((n.id().get() as u64) << 16) | code as u64;
    SameName {
        doc: n.document(),
        next_same: &ix.next_same,
        cur: ix.first.get(&key).map_or(0, |v| v.0),
    }
}

/// `src/child::nom` pour chaque nœud de `src` : équivalent de
/// `src.flat_map(|n| children_coded(n, ix, code))`, mais avec un type nommé au lieu d'une fermeture.
#[derive(Clone)]
pub struct ChildrenOf<'a, 'i: 'a, I> {
    src: I,
    ix: &'a DocIndex,
    code: u16,
    cur: Option<SameName<'a, 'i>>,
}

impl<'a, 'i: 'a, I: Iterator<Item = Node<'a, 'i>>> Iterator for ChildrenOf<'a, 'i, I> {
    type Item = Node<'a, 'i>;
    #[inline]
    fn next(&mut self) -> Option<Node<'a, 'i>> {
        loop {
            if let Some(c) = &mut self.cur {
                if let Some(n) = c.next() {
                    return Some(n);
                }
            }
            self.cur = Some(children_coded(self.src.next()?, self.ix, self.code));
        }
    }
}

#[inline(always)]
pub fn children_of<'a, 'i: 'a, I: Iterator<Item = Node<'a, 'i>>>(src: I, ix: &'a DocIndex, code: u16) -> ChildrenOf<'a, 'i, I> {
    ChildrenOf { src, ix, code, cur: None }
}

#[inline(always)]
pub fn child_elements<'a, 'i: 'a>(n: Node<'a, 'i>) -> impl Iterator<Item = Node<'a, 'i>> + Clone {
    n.children().filter(|c| c.is_element())
}

#[inline(always)]
pub fn text_children<'a, 'i: 'a>(n: Node<'a, 'i>) -> impl Iterator<Item = Node<'a, 'i>> + Clone {
    n.children().filter(|c| c.is_text())
}

/// Attribut sans namespace (`@currencyID`).
#[inline(always)]
pub fn attr<'a>(n: Node<'a, '_>, name: &str) -> Option<&'a str> {
    n.attribute(name)
}

/// Attribut éventuellement qualifié.
#[inline(always)]
pub fn attr_ns<'a>(n: Node<'a, '_>, ns: &'static str, local: &'static str) -> Option<&'a str> {
    if ns.is_empty() {
        n.attribute(local)
    } else {
        n.attribute((ns, local))
    }
}

#[inline(always)]
/// Axe `preceding::` (ordre non garanti, suffisant pour les tests existentiels).
pub fn preceding<'a, 'i: 'a>(n: Node<'a, 'i>) -> impl Iterator<Item = Node<'a, 'i>> + Clone {
    n.ancestors()
        .flat_map(|a| a.prev_siblings().skip(1))
        .flat_map(|s| s.descendants())
}

/// Axe `following::`.
pub fn following<'a, 'i: 'a>(n: Node<'a, 'i>) -> impl Iterator<Item = Node<'a, 'i>> + Clone {
    n.ancestors()
        .flat_map(|a| a.next_siblings().skip(1))
        .flat_map(|s| s.descendants())
}

#[inline(always)]
pub fn attr_values<'a, 'i: 'a>(n: Node<'a, 'i>) -> impl Iterator<Item = &'a str> + Clone {
    n.attributes().map(|a| a.value())
}

/// Le nœud est-il le nœud document (`/`) ?
#[inline(always)]
pub fn is_doc(n: Node) -> bool {
    n.node_type() == roxmltree::NodeType::Root
}

// ---------------------------------------------------------------------------
// Atomisation
// ---------------------------------------------------------------------------

/// Valeur textuelle d'un nœud (fn:string). Zero-copy pour les éléments feuilles.
#[inline]
pub fn string_value<'a>(n: Node<'a, '_>) -> Cow<'a, str> {
    if n.is_text() {
        return Cow::Borrowed(n.text().unwrap_or(""));
    }
    let mut it = n.children();
    match (it.next(), it.next()) {
        (None, _) => Cow::Borrowed(""),
        (Some(c), None) if c.is_text() => Cow::Borrowed(c.text().unwrap_or("")),
        _ => {
            let mut s = String::new();
            for d in n.descendants() {
                if d.is_text() {
                    s.push_str(d.text().unwrap_or(""));
                }
            }
            Cow::Owned(s)
        }
    }
}

/// Texte d'un élément feuille optionnel (`""` si absent).
#[inline(always)]
pub fn as_str<'a>(n: Option<Node<'a, '_>>) -> &'a str {
    match n {
        Some(n) => match string_value(n) {
            Cow::Borrowed(s) => s,
            // élément mixte : on ne renvoie que le premier texte pour rester zero-copy
            Cow::Owned(_) => n.text().unwrap_or(""),
        },
        None => "",
    }
}

#[inline(always)]
pub fn first_string<'a, 'i: 'a>(mut it: impl Iterator<Item = Node<'a, 'i>>) -> Cow<'a, str> {
    it.next().map(string_value).unwrap_or(Cow::Borrowed(""))
}

/// Conversion `xs:untypedAtomic -> xs:decimal` (on accepte aussi l'exposant des doubles).
#[inline]
pub fn parse_dec(s: &str) -> Option<Decimal> {
    let s = s.trim_matches(|c: char| c == ' ' || c == '\t' || c == '\n' || c == '\r');
    if s.is_empty() {
        return None;
    }
    let s = s.strip_prefix('+').unwrap_or(s);
    if let Ok(d) = Decimal::from_str_exact(s) {
        return Some(d);
    }
    if s.contains(['e', 'E']) {
        return Decimal::from_scientific(s).ok();
    }
    // "5." ou ".5" sont des xs:decimal valides
    if let Some(stripped) = s.strip_suffix('.') {
        return Decimal::from_str_exact(stripped).ok();
    }
    None
}

#[inline(always)]
pub fn node_dec(n: Node) -> Option<Decimal> {
    parse_dec(&string_value(n))
}

#[inline(always)]
pub fn as_dec(n: Option<Node>) -> Option<Decimal> {
    n.and_then(node_dec)
}

/// `xs:untypedAtomic -> xs:boolean`.
#[inline]
pub fn untyped_bool(s: &str) -> Option<bool> {
    match s.trim() {
        "true" | "1" => Some(true),
        "false" | "0" => Some(false),
        _ => None,
    }
}

/// Représentation canonique XPath d'un décimal (pas de zéros inutiles).
pub fn num_to_str<'a>(d: Option<Decimal>) -> Cow<'a, str> {
    match d {
        Some(d) => Cow::Owned(d.normalize().to_string()),
        None => Cow::Borrowed(""),
    }
}

/// `string(number(x))` : `None` y représente NaN.
pub fn num_to_str_nan<'a>(d: Option<Decimal>) -> Cow<'a, str> {
    match d {
        Some(_) => num_to_str(d),
        None => Cow::Borrowed("NaN"),
    }
}

// ---------------------------------------------------------------------------
// Booléens effectifs
// ---------------------------------------------------------------------------

#[inline(always)]
pub fn num_ebv(d: Option<Decimal>) -> bool {
    matches!(d, Some(d) if !d.is_zero())
}

#[inline(always)]
pub fn ebv_strs<'a>(mut it: impl Iterator<Item = Cow<'a, str>>) -> bool {
    it.next().is_some_and(|s| !s.is_empty())
}

#[inline(always)]
pub fn ebv_nums(mut it: impl Iterator<Item = Option<Decimal>>) -> bool {
    it.next().is_some_and(num_ebv)
}

// ---------------------------------------------------------------------------
// Comparaisons
// ---------------------------------------------------------------------------

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Op {
    Eq,
    Ne,
    Lt,
    Le,
    Gt,
    Ge,
}

#[inline(always)]
fn ord(o: std::cmp::Ordering, op: Op) -> bool {
    use std::cmp::Ordering::*;
    match op {
        Op::Eq => o == Equal,
        Op::Ne => o != Equal,
        Op::Lt => o == Less,
        Op::Le => o != Greater,
        Op::Gt => o == Greater,
        Op::Ge => o != Less,
    }
}

/// Comparaison numérique ; une séquence vide / NaN ne satisfait jamais la comparaison.
#[inline(always)]
pub fn cmp_num(a: Option<Decimal>, b: Option<Decimal>, op: Op) -> bool {
    match (a, b) {
        (Some(a), Some(b)) => ord(a.cmp(&b), op),
        _ => false,
    }
}

#[inline(always)]
pub fn cmp_str(a: &str, b: &str, op: Op) -> bool {
    match op {
        Op::Eq => a == b,
        Op::Ne => a != b,
        _ => ord(a.cmp(b), op),
    }
}

#[inline(always)]
pub fn cmp_bool(a: Option<bool>, b: Option<bool>, op: Op) -> bool {
    match (a, b) {
        (Some(a), Some(b)) => ord(a.cmp(&b), op),
        _ => false,
    }
}

// ---------------------------------------------------------------------------
// Arithmétique (xs:decimal partout : pas d'erreurs d'arrondi binaire)
// ---------------------------------------------------------------------------

#[inline(always)]
pub fn add(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_add(b?)
}
#[inline(always)]
pub fn sub(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_sub(b?)
}
#[inline(always)]
pub fn mul(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_mul(b?)
}
#[inline(always)]
pub fn div(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_div(b?)
}
#[inline(always)]
pub fn idiv(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_div(b?).map(|d| d.trunc())
}
#[inline(always)]
pub fn modulo(a: Option<Decimal>, b: Option<Decimal>) -> Option<Decimal> {
    a?.checked_rem(b?)
}
#[inline(always)]
pub fn neg(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| -a)
}

/// `fn:round` : arrondi au plus proche, les .5 vers +∞ (≠ `Decimal::round`).
#[inline(always)]
pub fn round(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| (a + Decimal::new(5, 1)).floor())
}

/// `fn:round($x, $precision)` (XPath 3).
#[inline]
pub fn round_prec(a: Option<Decimal>, p: Option<Decimal>) -> Option<Decimal> {
    let p = p?.to_i32()?;
    if p < 0 {
        return None;
    }
    let p = p as u32;
    a.map(|a| {
        a.round_dp_with_strategy(p, RoundingStrategy::MidpointTowardZero)
            .max(a.round_dp_with_strategy(p, RoundingStrategy::MidpointAwayFromZero))
    })
}

#[inline(always)]
pub fn abs(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| a.abs())
}
#[inline(always)]
pub fn floor(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| a.floor())
}
#[inline(always)]
pub fn ceiling(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| a.ceil())
}
#[inline(always)]
pub fn to_integer(a: Option<Decimal>) -> Option<Decimal> {
    a.map(|a| a.trunc())
}

/// Cast strict `xs:untypedAtomic -> xs:integer`.
pub fn parse_int(s: &str) -> Option<Decimal> {
    let t = s.trim();
    let digits = t.strip_prefix(['+', '-']).unwrap_or(t);
    if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    Decimal::from_str_exact(t.strip_prefix('+').unwrap_or(t)).ok()
}

pub fn castable_int(s: &str) -> bool {
    parse_int(s).is_some()
}
pub fn castable_dec(s: &str) -> bool {
    let t = s.trim();
    !t.contains(['e', 'E']) && parse_dec(t).is_some()
}

/// Validation lexicale d'un `xs:date` (YYYY-MM-DD avec fuseau optionnel).
pub fn is_date(s: &str) -> bool {
    let b = s.trim().as_bytes();
    if b.len() < 10 {
        return false;
    }
    let num = |r: std::ops::Range<usize>| -> Option<u32> {
        std::str::from_utf8(&b[r]).ok()?.parse().ok()
    };
    let ok_shape = b[4] == b'-'
        && b[7] == b'-'
        && b[..4]
            .iter()
            .chain(&b[5..7])
            .chain(&b[8..10])
            .all(u8::is_ascii_digit);
    if !ok_shape {
        return false;
    }
    let (y, m, d) = (
        num(0..4).unwrap_or(0),
        num(5..7).unwrap_or(0),
        num(8..10).unwrap_or(0),
    );
    let leap = (y % 4 == 0 && y % 100 != 0) || y % 400 == 0;
    let dim = [
        31,
        if leap { 29 } else { 28 },
        31,
        30,
        31,
        30,
        31,
        31,
        30,
        31,
        30,
        31,
    ];
    (1..=12).contains(&m) && d >= 1 && d <= dim[(m - 1) as usize] && {
        let tz = &b[10..];
        tz.is_empty()
            || tz == b"Z"
            || (tz.len() == 6 && (tz[0] == b'+' || tz[0] == b'-') && tz[3] == b':')
    }
}

/// `xs:date(x)` : on garde la forme lexicale (YYYY-MM-DD se compare bien en lexicographique).
pub fn to_date<'a>(s: Cow<'a, str>) -> Cow<'a, str> {
    if !is_date(&s) {
        return Cow::Borrowed("");
    }
    match s {
        Cow::Borrowed(b) => Cow::Borrowed(&b.trim()[..10]),
        Cow::Owned(o) => Cow::Owned(o.trim()[..10].to_string()),
    }
}

pub fn range(
    a: Option<Decimal>,
    b: Option<Decimal>,
) -> impl Iterator<Item = Option<Decimal>> + Clone {
    let a = a.and_then(|a| a.to_i64()).unwrap_or(1);
    let b = b.and_then(|b| b.to_i64()).unwrap_or(0);
    (a..=b).map(|i| Some(Decimal::from(i)))
}

/// Prédicat positionnel dynamique `$seq[$i]` (1-based ; position non entière = vide).
pub fn at<I: Iterator>(it: I, pos: Option<Decimal>) -> std::iter::Take<std::iter::Skip<I>> {
    match pos {
        Some(p) if p.fract().is_zero() && p >= Decimal::ONE => {
            let k = p.to_usize().unwrap_or(usize::MAX);
            it.skip(k - 1).take(1)
        }
        // `take(0)` n'avance jamais l'itérateur : le `skip` ne sert qu'à garder le même type.
        _ => it.skip(usize::MAX).take(0),
    }
}

pub fn sum_opt(it: impl Iterator<Item = Option<Decimal>>) -> Option<Decimal> {
    let mut acc = Decimal::ZERO;
    for v in it {
        acc = acc.checked_add(v?)?;
    }
    Some(acc)
}

/// `sum()` sur des nœuds. `None` si une valeur n'est pas numérique.
#[inline]
pub fn sum_nodes<'a, 'i: 'a>(it: impl Iterator<Item = Node<'a, 'i>>) -> Option<Decimal> {
    sum_opt(it.map(node_dec))
}

/// Variante « API utilisateur » : les valeurs non numériques comptent pour 0.
#[inline]
pub fn sum_decimals<'a, 'i: 'a>(it: impl Iterator<Item = Node<'a, 'i>>) -> Decimal {
    it.filter_map(node_dec).sum()
}

pub fn count<T>(it: impl Iterator<Item = T>) -> Option<Decimal> {
    Some(Decimal::from(it.count()))
}

// ---------------------------------------------------------------------------
// Chaînes
// ---------------------------------------------------------------------------

#[inline]
fn is_xml_ws(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\r')
}

/// `normalize-space` : zero-copy quand la chaîne est déjà normalisée (cas le plus fréquent).
#[inline]
pub fn normalize_space(s: &str) -> Cow<'_, str> {
    let bytes = s.as_bytes();
    let already = !bytes.first().is_some_and(|b| b.is_ascii_whitespace())
        && !bytes.last().is_some_and(|b| b.is_ascii_whitespace())
        && !bytes
            .windows(2)
            .any(|w| w[0].is_ascii_whitespace() && w[1].is_ascii_whitespace())
        && !bytes
            .iter()
            .any(|&b| b == b'\t' || b == b'\n' || b == b'\r');
    if already {
        return Cow::Borrowed(s);
    }
    let mut out = String::with_capacity(s.len());
    for w in s.split(is_xml_ws).filter(|w| !w.is_empty()) {
        if !out.is_empty() {
            out.push(' ');
        }
        out.push_str(w);
    }
    Cow::Owned(out)
}

/// Version qui conserve la durée de vie du document.
#[inline]
pub fn normalize_space_cow(s: Cow<'_, str>) -> Cow<'_, str> {
    match s {
        Cow::Borrowed(b) => normalize_space(b),
        Cow::Owned(o) => match normalize_space(&o) {
            Cow::Borrowed(_) => Cow::Owned(o),
            Cow::Owned(n) => Cow::Owned(n),
        },
    }
}

#[inline]
pub fn upper_case(s: Cow<'_, str>) -> Cow<'_, str> {
    if s.chars().any(|c| c.is_lowercase()) {
        Cow::Owned(s.to_uppercase())
    } else {
        s
    }
}

#[inline]
pub fn lower_case(s: Cow<'_, str>) -> Cow<'_, str> {
    if s.chars().any(|c| c.is_uppercase()) {
        Cow::Owned(s.to_lowercase())
    } else {
        s
    }
}

#[inline(always)]
pub fn string_length(s: &str) -> Option<Decimal> {
    Some(Decimal::from(s.chars().count()))
}

#[inline]
fn slice_cow<'a>(s: Cow<'a, str>, start: usize, end: usize) -> Cow<'a, str> {
    match s {
        Cow::Borrowed(b) => Cow::Borrowed(&b[start..end]),
        Cow::Owned(o) => Cow::Owned(o[start..end].to_string()),
    }
}

pub fn substring_after<'a>(s: Cow<'a, str>, pat: &str) -> Cow<'a, str> {
    match s.find(pat) {
        Some(i) => {
            let len = s.len();
            slice_cow(s, i + pat.len(), len)
        }
        None => Cow::Borrowed(""),
    }
}

pub fn substring_before<'a>(s: Cow<'a, str>, pat: &str) -> Cow<'a, str> {
    match s.find(pat) {
        Some(i) if !pat.is_empty() => slice_cow(s, 0, i),
        _ => Cow::Borrowed(""),
    }
}

/// `fn:substring` avec la sémantique d'arrondi XPath (positions 1-based, caractères Unicode).
pub fn substring<'a>(
    s: Cow<'a, str>,
    start: Option<Decimal>,
    len: Option<Option<Decimal>>,
) -> Cow<'a, str> {
    let Some(start) = round(start) else {
        return Cow::Borrowed("");
    };
    let end = match len {
        None => None,
        Some(None) => return Cow::Borrowed(""),
        Some(Some(l)) => Some(start + round(Some(l)).unwrap_or_default()),
    };
    let mut first = None;
    let mut last = s.len();
    let mut found_end = false;
    for (pos, (byte_i, _)) in s.char_indices().enumerate() {
        let p = Decimal::from(pos as u64 + 1);
        if first.is_none() && p >= start && end.is_none_or(|e| p < e) {
            first = Some(byte_i);
        }
        if first.is_some() && !found_end && end.is_some_and(|e| p >= e) {
            last = byte_i;
            found_end = true;
        }
    }
    match first {
        Some(f) => slice_cow(s, f, last),
        None => Cow::Borrowed(""),
    }
}

pub fn translate<'a>(s: Cow<'a, str>, from: &str, to: &str) -> Cow<'a, str> {
    if !s.chars().any(|c| from.contains(c)) {
        return s;
    }
    let from: Vec<char> = from.chars().collect();
    let to: Vec<char> = to.chars().collect();
    let mut out = String::with_capacity(s.len());
    for c in s.chars() {
        match from.iter().position(|&f| f == c) {
            Some(i) => {
                if let Some(&t) = to.get(i) {
                    out.push(t)
                }
            }
            None => out.push(c),
        }
    }
    Cow::Owned(out)
}

pub fn string_join<'a, S: AsRef<str>>(it: impl Iterator<Item = S>, sep: &str) -> Cow<'a, str> {
    let mut out = String::new();
    for (i, s) in it.enumerate() {
        if i > 0 {
            out.push_str(sep);
        }
        out.push_str(s.as_ref());
    }
    Cow::Owned(out)
}

pub fn codepoints(s: &str) -> std::vec::IntoIter<Option<Decimal>> {
    s.chars()
        .map(|c| Some(Decimal::from(c as u32)))
        .collect::<Vec<_>>()
        .into_iter()
}

pub fn codepoints_to_string<'a>(it: impl Iterator<Item = Option<Decimal>>) -> Cow<'a, str> {
    Cow::Owned(
        it.filter_map(|d| d.and_then(|d| d.to_u32()).and_then(char::from_u32))
            .collect(),
    )
}

pub fn distinct<'a>(it: impl Iterator<Item = Cow<'a, str>>) -> std::vec::IntoIter<Cow<'a, str>> {
    let mut v: Vec<Cow<'a, str>> = Vec::new();
    for s in it {
        if !v.contains(&s) {
            v.push(s);
        }
    }
    v.into_iter()
}

pub fn reverse<T>(it: impl Iterator<Item = T>) -> std::iter::Rev<std::vec::IntoIter<T>> {
    it.collect::<Vec<_>>().into_iter().rev()
}

/// `format-integer($n, '00')` (seules les images composées de zéros/chiffres sont gérées).
pub fn format_integer<'a>(n: Option<Decimal>, picture: &str) -> Cow<'a, str> {
    let Some(n) = n.and_then(|n| n.to_i64()) else {
        return Cow::Borrowed("");
    };
    let width = picture.chars().filter(|c| c.is_ascii_digit()).count();
    Cow::Owned(format!("{:0width$}", n, width = width))
}

pub fn local_name<'a>(n: Node<'a, '_>) -> Cow<'a, str> {
    if n.is_element() {
        Cow::Borrowed(n.tag_name().name())
    } else {
        Cow::Borrowed("")
    }
}

/// `fn:name()` : le nom qualifié tel qu'écrit dans le source (zero-copy).
pub fn qname<'a>(n: Node<'a, '_>) -> Cow<'a, str> {
    if !n.is_element() {
        return Cow::Borrowed("");
    }
    let text: &'a str = n.document().input_text();
    let start = n.range().start + 1; // après '<'
    let rest = &text[start..];
    let len = rest
        .bytes()
        .position(|b| matches!(b, b' ' | b'\t' | b'\n' | b'\r' | b'>' | b'/'))
        .unwrap_or(rest.len());
    Cow::Borrowed(&rest[..len])
}

// ---------------------------------------------------------------------------
// Regex (compilées une seule fois par site d'appel via OnceLock)
// ---------------------------------------------------------------------------

#[inline(always)]
pub fn re(cell: &'static OnceLock<Regex>, pattern: &'static str) -> &'static Regex {
    cell.get_or_init(|| Regex::new(pattern).expect("regex validée à la compilation"))
}

pub fn replace<'a>(s: Cow<'a, str>, re: &Regex, rep: &str) -> Cow<'a, str> {
    match re.replace_all(&s, rep) {
        Cow::Borrowed(_) => s,
        Cow::Owned(o) => Cow::Owned(o),
    }
}

pub fn tokenize<'a>(s: Cow<'a, str>, re: &Regex) -> std::vec::IntoIter<Cow<'a, str>> {
    if s.is_empty() {
        return Vec::new().into_iter();
    }
    match s {
        Cow::Borrowed(b) => re
            .split(b)
            .map(Cow::Borrowed)
            .collect::<Vec<_>>()
            .into_iter(),
        Cow::Owned(o) => re
            .split(&o)
            .map(|p| Cow::Owned(p.to_string()))
            .collect::<Vec<_>>()
            .into_iter(),
    }
}

/// Itérateur à deux branches (pour `if ... then <nœuds> else <nœuds>`).
#[derive(Clone)]
pub enum Either<L, R> {
    L(L),
    R(R),
}

impl<T, L: Iterator<Item = T>, R: Iterator<Item = T>> Iterator for Either<L, R> {
    type Item = T;
    #[inline(always)]
    fn next(&mut self) -> Option<T> {
        match self {
            Either::L(l) => l.next(),
            Either::R(r) => r.next(),
        }
    }
}

// ---------------------------------------------------------------------------
// Localisation (uniquement en cas d'erreur)
// ---------------------------------------------------------------------------

pub fn location(n: Node) -> String {
    let mut parts = Vec::new();
    let mut cur = Some(n);
    while let Some(c) = cur {
        if c.is_element() {
            let name = c.tag_name().name();
            let pos = c
                .prev_siblings()
                .filter(|s| s.is_element() && s.tag_name() == c.tag_name())
                .count();
            parts.push(format!("{}[{}]", name, pos));
        }
        cur = c.parent();
    }
    let mut out = String::new();
    for p in parts.iter().rev() {
        out.push('/');
        out.push_str(p);
    }
    out
}

// ---------------------------------------------------------------------------
// Fonctions `u:*` du Schematron Peppol, réimplémentées nativement.
// (Le transpileur les connaît via une table dans build/xpath.rs.)
// ---------------------------------------------------------------------------

pub mod ext {
    use super::*;

    fn digits(s: &str) -> Option<Vec<i64>> {
        s.chars()
            .map(|c| c.to_digit(10).map(|d| d as i64))
            .collect()
    }

    /// u:gln — GTIN/GLN mod 10.
    pub fn gln(val: &str) -> bool {
        let Some(d) = digits(val) else { return false };
        let Some((&check, body)) = d.split_last() else {
            return false;
        };
        let sum: i64 = body
            .iter()
            .rev()
            .enumerate()
            .map(|(i, &v)| v * if i % 2 == 0 { 3 } else { 1 })
            .sum();
        (10 - sum % 10) % 10 == check
    }

    /// u:slack
    pub fn slack(exp: Option<Decimal>, val: Option<Decimal>, slack: Option<Decimal>) -> bool {
        match (exp, val, slack) {
            (Some(e), Some(v), Some(s)) => e + s >= v && e - s <= v,
            _ => false,
        }
    }

    /// u:mod11 (numéros d'organisation norvégiens)
    pub fn mod11(val: &str) -> bool {
        let Some(d) = digits(val) else { return false };
        if d.iter().all(|&x| x == 0) {
            return false;
        }
        let Some((&check, body)) = d.split_last() else {
            return false;
        };
        let sum: i64 = body
            .iter()
            .rev()
            .enumerate()
            .map(|(i, &v)| v * ((i as i64 % 6) + 2))
            .sum();
        (11 - sum % 11) % 11 == check
    }

    /// u:mod97-0208 (numéros d'entreprise belges)
    pub fn mod97_0208(val: &str) -> bool {
        let chars: Vec<char> = val.chars().collect();
        if chars.len() < 10 {
            return false;
        }
        let base: String = chars[..8].iter().collect();
        let check: String = chars[8..10].iter().collect();
        match (base.parse::<i64>(), check.parse::<i64>()) {
            (Ok(b), Ok(c)) => 97 - b % 97 == c,
            _ => false,
        }
    }

    /// u:abn (Australian Business Number)
    pub fn abn(val: &str) -> bool {
        let c: Vec<i64> = val.chars().take(11).map(|c| c as i64).collect();
        if c.len() < 11 {
            return false;
        }
        let w = [10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19];
        let mut sum = (c[0] - 49) * w[0];
        for i in 1..11 {
            sum += (c[i] - 48) * w[i];
        }
        sum % 89 == 0
    }

    /// u:TinVerification (Grèce)
    pub fn tin_verification(val: &str) -> bool {
        let Some(d) = digits(val) else { return false };
        if d.len() < 9 {
            return false;
        }
        let sum: i64 = (0..8).map(|i| d[i] * (1 << (8 - i))).sum();
        (sum % 11) % 10 == d[8]
    }

    /// u:checkSEOrgnr (Luhn)
    pub fn check_se_orgnr(val: &str) -> bool {
        let Some(d) = digits(val) else { return false };
        if d.len() < 10 {
            return false;
        }
        let main = &d[..9];
        let sum: i64 = main
            .iter()
            .rev()
            .enumerate()
            .map(|(i, &v)| {
                if i % 2 == 0 {
                    (v * 2) % 10 + (v * 2) / 10
                } else {
                    v
                }
            })
            .sum();
        (10 - sum % 10) % 10 == d[9]
    }

    /// u:mod89-LU_VAT
    pub fn mod89_lu_vat(val: &str) -> bool {
        let n: Vec<char> = val.trim().to_uppercase().chars().collect();
        if n.len() < 10 {
            return false;
        }
        let base: String = n[2..8].iter().collect();
        let check: String = n[8..10].iter().collect();
        match base.parse::<i64>() {
            Ok(b) => format!("{:02}", b % 89) == check,
            Err(_) => false,
        }
    }

    fn is_letters(s: &str) -> bool {
        s.chars().all(|c| c.is_ascii_alphabetic())
    }

    fn sub(s: &[char], start: usize, len: usize) -> String {
        s.iter().skip(start - 1).take(len).collect()
    }

    /// u:checkCodiceIPA
    pub fn check_codice_ipa(val: &str) -> bool {
        val.chars().count() == 6 && val.chars().all(|c| c.is_ascii_alphanumeric())
    }

    /// u:checkCF16
    pub fn check_cf16(val: &str) -> bool {
        let c: Vec<char> = val.chars().collect();
        is_letters(&sub(&c, 1, 6))
            && castable_int(&sub(&c, 7, 2))
            && is_letters(&sub(&c, 9, 1))
            && castable_int(&sub(&c, 10, 2))
            && castable_int(&sub(&c, 15, 1))
            && is_letters(&sub(&c, 16, 1))
    }

    /// u:checkCF (codice fiscale italien)
    pub fn check_cf(val: &str) -> bool {
        match val.chars().count() {
            16 => check_cf16(val),
            11 => castable_int(val),
            _ => false,
        }
    }

    fn add_piva(arg: &str, pari: bool) -> i64 {
        if !castable_int(arg) {
            return 0;
        }
        let d = arg.chars().next().and_then(|c| c.to_digit(10)).unwrap_or(0) as usize;
        let mapped = if pari {
            b"0246813579"[d] - b'0'
        } else {
            d as u8
        } as i64;
        mapped + add_piva(&arg[arg.chars().next().map_or(0, char::len_utf8)..], !pari)
    }

    /// u:checkPIVA (renvoie 0 si la partita IVA est valide)
    pub fn check_piva(val: &str) -> Option<Decimal> {
        Some(Decimal::from(if !castable_int(val) {
            1
        } else {
            add_piva(val, false) % 10
        }))
    }

    /// u:checkPIVAseIT
    pub fn check_piva_se_it(val: &str) -> bool {
        let c: Vec<char> = val.chars().collect();
        let paese = sub(&c, 1, 2);
        if paese == "IT" || paese == "it" {
            let codice: String = c.iter().skip(2).collect();
            codice.chars().count() == 11 && check_piva(&codice) == Some(Decimal::ZERO)
        } else {
            true
        }
    }

    /// u:check-lux-0240 (matricule luxembourgeois)
    pub fn check_lux_0240(val: &str) -> bool {
        let Some(d) = (val.len() == 11).then(|| digits(val)).flatten() else {
            return false;
        };
        let typecode = d[4] * 10 + d[5];
        if !(20..=99).contains(&typecode) {
            return false;
        }
        let w = [5, 4, 3, 2, 7, 6, 5, 4, 3, 2];
        let wsum: i64 = (0..10).map(|i| d[i] * w[i]).sum();
        let rem = wsum % 11;
        let exp11 = if rem == 0 { 0 } else { 11 - rem };
        let exp12 = match rem {
            0 => 1,
            1 => 0,
            r => 12 - r,
        };
        if typecode == 24 {
            d[10] == exp11 || d[10] == exp12
        } else {
            d[10] == exp11
        }
    }
}
