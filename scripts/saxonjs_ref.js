// Référence SaxonJS : exécute un XSLT Schematron précompilé (SEF) sur des fichiers
// et affiche une ligne JSON par fichier : {file, errors:[{id,flag,location}]}.
// Le SEF est chargé une seule fois ; avec --bench N, mesure uniquement l'exécution.
//   node saxonjs_ref.js rules.sef.json [--bench N] fichiers...
const SaxonJS = require('saxon-js');
const fs = require('fs');
const args = process.argv.slice(2);
const sef = args.shift();
let bench = 0;
if (args[0] === '--bench') { args.shift(); bench = parseInt(args.shift(), 10); }
const exported = JSON.parse(fs.readFileSync(sef, 'utf8'));
const SVRL = 'http://purl.oclc.org/dsdl/svrl';

function run(xml) {
  const r = SaxonJS.transform({ stylesheetInternal: exported, sourceText: xml, destination: 'serialized' }, 'sync');
  return r.principalResult;
}

function errors(svrl) {
  const out = [];
  const re = /<svrl:(failed-assert|successful-report)\b([^>]*)>/g;
  let m;
  while ((m = re.exec(svrl))) {
    const attr = n => { const a = new RegExp('\\b' + n + '="([^"]*)"').exec(m[2]); return a ? a[1] : null; };
    out.push({ id: attr('id'), flag: attr('flag'), location: attr('location') });
  }
  return out;
}

const inputs = args.map(f => [f, fs.readFileSync(f, 'utf8')]);
if (bench > 0) {
  for (const [, xml] of inputs) run(xml); // warm-up
  for (const [f, xml] of inputs) {
    const t0 = process.hrtime.bigint();
    for (let i = 0; i < bench; i++) run(xml);
    const dt = Number(process.hrtime.bigint() - t0) / bench / 1e3;
    console.log(JSON.stringify({ file: f, us_per_doc: dt }));
  }
} else {
  for (const [f, xml] of inputs) {
    try { console.log(JSON.stringify({ file: f, errors: errors(run(xml)) })); }
    catch (e) { console.log(JSON.stringify({ file: f, error: String(e) })); }
  }
}
