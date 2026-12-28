// Writes THIRD_PARTY_NOTICES: the licence text of everything a jaira binary
// carries that is not jaira's own. MIT, BSD and Apache-2.0 all require it in
// a binary download, so .goreleaser.yaml packs the file into every archive.
//
//   node scripts/third-party-notices.mjs --write
//   node scripts/third-party-notices.mjs --check   # CI: fails when it is stale
//
// The list is read from the builds, not from go.mod or package.json: the Go
// packages linked on each released platform, and what Vite really bundles into
// the page, plus what was copied into it by hand (vendoredEntries). Needs go,
// and 'npm ci' run in core/web/ui.
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const ui = join(root, 'core/web/ui');
const target = join(root, 'THIRD_PARTY_NOTICES');
// goos and goarch of .goreleaser.yaml.
const platforms = ['linux', 'darwin', 'windows'].flatMap((os) => ['amd64', 'arm64'].map((arch) => [os, arch]));

const clean = (s) => s.replace(/\r\n?/g, '\n').replace(/[ \t]+$/gm, '').replace(/^\n+|\n+$/g, '');
const read = (file) => clean(readFileSync(file, 'utf8'));
const byName = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
const go = (args, env = {}) => execFileSync('go', args, { cwd: root, encoding: 'utf8', env: { ...process.env, ...env }, stdio: ['ignore', 'pipe', 'inherit'] }).trim();
const licenceFiles = (dir) => readdirSync(dir).filter((f) => /^(licen[sc]e|copying|notice|patents)([.-]|$)/i.test(f) && !f.endsWith('.go')).sort(byName).map((f) => join(dir, f));

// The Apache licence names no holder; the source headers do.
const COPYRIGHT = /(copyright|\(c\)|©).*(\d{4}|authors|contributors)/i;
function entry(name, licences, sources) {
  if (!licences.length || !licences.some((t) => t.trim())) throw new Error(`${name}: no licence text found`);
  const parts = [...licences];
  if (!/^\W*copyright\s+(\(c\)|©|\d{4})/im.test(licences.join('\n'))) {
    const lines = new Set();
    for (const f of sources) for (const l of read(f).split('\n').slice(0, 5)) if (COPYRIGHT.test(l)) lines.add(l.replace(/^[\s/*!]+|[\s*/]+$/g, ''));
    if (!lines.size) throw new Error(`${name}: no copyright line found, neither in its licence nor in its sources`);
    parts.unshift([...lines].sort(byName).join('\n'));
  }
  return { name, text: parts.join('\n\n') };
}

function goEntries() {
  const modules = new Map(); // "path version" -> { dir, packages }
  for (const [GOOS, GOARCH] of platforms) {
    const out = go(['list', '-deps', '-f', '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}\t{{.Dir}}\t{{$.Dir}}{{end}}{{end}}', './cmd/jaira'], { GOOS, GOARCH, CGO_ENABLED: '0' });
    for (const line of out.split('\n').filter(Boolean)) {
      const [name, dir, pkg] = line.split('\t');
      if (!modules.has(name)) modules.set(name, { dir, packages: new Set() });
      modules.get(name).packages.add(pkg);
    }
  }
  const std = entry('Go standard library and runtime', licenceFiles(go(['env', 'GOROOT'])).map(read), []);
  return [std, ...[...modules].sort(([a], [b]) => byName(a, b)).map(([name, { dir, packages }]) => {
    const dirs = new Set([dir]);
    for (const p of packages) for (let d = p; d.length > dir.length; d = dirname(d)) dirs.add(d);
    const sources = [...packages].flatMap((p) => readdirSync(p).filter((f) => f.endsWith('.go')).map((f) => join(p, f)));
    return entry(name, [...dirs].sort(byName).flatMap(licenceFiles).map(read), sources);
  })];
}

// Vite's licence list knows only modules that lie in a package folder. Code a
// build tool injects has a virtual id instead, and would go unnoticed.
const refuseInjected = {
  name: 'refuse-injected',
  generateBundle(_, bundle) {
    for (const chunk of Object.values(bundle)) for (const [id, m] of Object.entries(chunk.modules ?? {}))
      if (m.renderedLength && id.startsWith('\0')) throw new Error(`${id.slice(1)}: a build tool put this into the page, and its licence is not listed`);
  },
};

async function pageEntries() {
  const { build } = await import(pathToFileURL(createRequire(join(ui, 'package.json')).resolve('vite')));
  const outDir = mkdtempSync(join(tmpdir(), 'jaira-notices-'));
  try {
    await build({ root: ui, logLevel: 'error', plugins: [refuseInjected], build: { outDir, license: { fileName: 'licences.json' } } });
    return JSON.parse(read(join(outDir, 'licences.json'))).sort((a, b) => byName(a.name, b.name)).map(({ name, version }) => {
      const dir = join(ui, 'node_modules', name);
      const { module, main } = JSON.parse(read(join(dir, 'package.json')));
      return entry(`${name} ${version}`, licenceFiles(dir).map(read), [module ?? main].filter(Boolean).map((f) => join(dir, f)));
    });
  } finally {
    rmSync(outDir, { recursive: true, force: true });
  }
}

// Copied into the page by hand, so neither build list knows them.
function vendoredEntries() {
  return [['Astryx theme-neutral 0.7.33', 'astryx-theme-neutral.txt'], ['Figtree 5.3.1 (font)', 'figtree.txt']]
    .map(([name, file]) => entry(name, [read(join(ui, 'licences', file))], []));
}

const mode = process.argv[2];
if (!['--write', '--check'].includes(mode)) {
  console.error('usage: node scripts/third-party-notices.mjs --write | --check');
  process.exit(2);
}
const entries = [...goEntries(), ...(await pageEntries()), ...vendoredEntries()];
const rule = '='.repeat(78);
const text = `jaira is MIT licensed (see LICENSE). Its binary also carries the software below,
each under its own licence. Generated by scripts/third-party-notices.mjs.

${entries.map((e) => `${rule}\n${e.name}\n${rule}\n\n${e.text}\n`).join('\n')}`;

if (mode === '--write') {
  writeFileSync(target, text);
  console.log(`THIRD_PARTY_NOTICES: ${entries.length} entries`);
} else {
  let have = '';
  try { have = read(target); } catch (e) { if (e.code !== 'ENOENT') throw e; }
  const missing = entries.filter((e) => !have.includes(`${rule}\n${e.name}\n${rule}\n\n${e.text}`));
  for (const e of missing) console.error(`missing or outdated: ${e.name}`);
  if (have !== clean(text)) {
    console.error("THIRD_PARTY_NOTICES is stale: run 'npm ci' in core/web/ui, then 'node scripts/third-party-notices.mjs --write', and commit it");
    process.exit(1);
  }
}
