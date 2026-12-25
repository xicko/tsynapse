import { readdirSync, readFileSync, statSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';

const require = createRequire(import.meta.url);
const names = /^(licen[cs]es?|copying|copyright|notice|patents|unlicense)([-._].*)?$/i;
const code = /\.(c|cjs|go|h|html|js|json|map|mjs|py|rs|ts)$/i;

export function textsIn(folder) {
  return readdirSync(folder)
    .filter((name) => names.test(name) && !code.test(name))
    .sort()
    .map((name) => join(folder, name))
    .filter((path) => statSync(path).isFile())
    .map((path) => readFileSync(path, 'utf8').replaceAll('\r\n', '\n').trim())
    .filter(Boolean);
}

export function textsUpTo(top, folder) {
  const found = [];
  for (let place = folder; place.length > top.length; place = dirname(place)) {
    found.push(...textsIn(place));
  }
  return found;
}

export function standardTexts(terms = '') {
  const known = require('spdx-license-list');
  return terms
    .split(/[\s()/]+/)
    .filter((word) => Object.hasOwn(known, word))
    .map((word) => require(`spdx-license-list/licenses/${word}`).licenseText.trim());
}
