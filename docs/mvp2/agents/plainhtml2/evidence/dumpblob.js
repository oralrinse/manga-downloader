// Throwaway recon: load the obfuscated reader-blob.js in a stub sandbox and
// dump its decoded string table. Not part of the product.
const fs = require('fs');
const vm = require('vm');
const path = 'H:/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/plainhtml2/evidence/reader-blob.js';
const src = fs.readFileSync(path, 'utf8');
const sandbox = {
  console,
  document: {
    querySelector: () => null,
    querySelectorAll: () => [],
    getElementById: () => null,
    addEventListener: () => {},
    createElement: () => ({ style: {}, setAttribute() {}, appendChild() {} }),
    documentElement: { style: {}, classList: { add() {}, remove() {} } },
    body: { appendChild() {}, classList: { add() {}, remove() {} } },
  },
  window: {},
  location: { href: 'https://hentaireader.org/read/57011' },
  MutationObserver: class { observe() {} },
  IntersectionObserver: class { observe() {} },
  localStorage: { getItem: () => null, setItem() {} },
  navigator: { userAgent: 'node' },
  setTimeout: () => {},
  fetch: () => Promise.reject(new Error('no fetch')),
  XMLHttpRequest: class {},
  atob: (s) => Buffer.from(s, 'base64').toString('binary'),
  btoa: (s) => Buffer.from(s, 'binary').toString('base64'),
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
try {
  vm.runInNewContext(src, sandbox, { timeout: 5000 });
} catch (e) {
  console.log('RUN ERROR:', e.message);
}
const dec = sandbox.a0_0x21cd;
if (!dec) {
  console.log('no decoder; keys:', Object.keys(sandbox).filter(k => k.startsWith('a0_')));
  process.exit(0);
}
const seen = new Set();
for (let i = 0; i < 600; i++) {
  let s;
  try { s = dec(0x8b + i); } catch (e) { break; }
  if (typeof s !== 'string' || seen.has(s)) continue;
  seen.add(s);
  if (/^[\x20-\x7e]{2,200}$/.test(s)) console.log(i, JSON.stringify(s));
}
