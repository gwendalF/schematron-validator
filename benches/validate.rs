//! Benchmarks Criterion sur les factures d'exemple officielles Peppol / EN16931.
//!
//!   cargo bench                    # tout
//!   cargo bench -- peppol          # filtre
//!
//! Chaque mesure inclut le parse roxmltree + la validation (comme un appel réel).
//! `parse_only` donne la part du parseur XML.

use std::hint::black_box;
use std::path::PathBuf;

use criterion::{criterion_group, criterion_main, BenchmarkId, Criterion, Throughput};
use schematron_codegen::generated::{en16931_ubl, peppol_en16931_ubl};

fn corpus() -> Vec<(String, String)> {
    let dir = PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/examples");
    let mut v: Vec<_> = std::fs::read_dir(dir)
        .unwrap()
        .map(|e| e.unwrap().path())
        .filter(|p| p.extension().is_some_and(|e| e == "xml"))
        .map(|p| (p.file_name().unwrap().to_string_lossy().into_owned(), std::fs::read_to_string(&p).unwrap()))
        .collect();
    v.sort();
    v
}

fn bench(c: &mut Criterion) {
    let files = corpus();
    let total_bytes: usize = files.iter().map(|(_, x)| x.len()).sum();

    // Corpus complet : une itération = toutes les factures.
    let mut g = c.benchmark_group("corpus");
    g.throughput(Throughput::Elements(files.len() as u64));
    g.bench_function("parse_only", |b| {
        b.iter(|| {
            for (_, xml) in &files {
                black_box(roxmltree::Document::parse(black_box(xml)).unwrap());
            }
        })
    });
    g.bench_function("en16931", |b| {
        b.iter(|| {
            for (_, xml) in &files {
                let doc = roxmltree::Document::parse(black_box(xml)).unwrap();
                black_box(en16931_ubl::validate(&doc));
            }
        })
    });
    g.bench_function("peppol_full", |b| {
        // validation Peppol BIS 3 complète = règles CEN + règles Peppol
        b.iter(|| {
            for (_, xml) in &files {
                let doc = roxmltree::Document::parse(black_box(xml)).unwrap();
                black_box(en16931_ubl::validate(&doc));
                black_box(peppol_en16931_ubl::validate(&doc));
            }
        })
    });
    g.finish();
    eprintln!("corpus : {} fichiers, {} Ko", files.len(), total_bytes / 1024);

    // Quelques factures individuelles (petite, moyenne, la plus grosse).
    let mut by_size = files.clone();
    by_size.sort_by_key(|(_, x)| x.len());
    let picks = [by_size.first().unwrap(), &by_size[by_size.len() / 2], by_size.last().unwrap()];
    let mut g = c.benchmark_group("per_invoice_peppol_full");
    for (name, xml) in picks {
        g.throughput(Throughput::Bytes(xml.len() as u64));
        g.bench_with_input(BenchmarkId::from_parameter(name), xml, |b, xml| {
            b.iter(|| {
                let doc = roxmltree::Document::parse(black_box(xml)).unwrap();
                black_box(en16931_ubl::validate(&doc));
                black_box(peppol_en16931_ubl::validate(&doc));
            })
        });
    }
    g.finish();
}

criterion_group!(benches, bench);
criterion_main!(benches);
