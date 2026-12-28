import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { ask } from './ask.mjs';
import { describeWorks } from './document.mjs';
import { textsIn, textsUpTo } from './texts.mjs';

const embedded = ['internal', 'licenses', 'licenses.txt'];
const fields = '{{.Path}}\t{{.Version}}\t{{.Dir}}';
const listed = `{{with .Module}}{{if not .Main}}${fields}{{end}}{{end}}\t{{.Dir}}`;

export function worksInProgram({ server, environment, choices = [] }) {
  const go = (...options) => ask('go', options, { folder: server, environment });
  const works = new Map();
  for (const found of go('list', ...choices, '-deps', '-f', listed, './cmd/tsyn').split('\n')) {
    const [name, version, top, folder] = found.split('\t');
    if (!name || !folder) continue;
    const work = works.get(name) ?? {
      name,
      version,
      source: `https://pkg.go.dev/${name}@${version}`,
      texts: textsIn(top),
    };
    work.texts.push(...textsUpTo(top, folder));
    works.set(name, work);
  }
  const [root, version] = go('env', 'GOROOT', 'GOVERSION').split('\n');
  const own = { name: 'Go', version: version.replace(/^go/, ''), source: 'https://go.dev' };
  return [{ ...own, texts: textsIn(root) }, ...works.values()];
}

export function withLicenses([command, ...options], { server, environment }) {
  const choices = options.filter((option) => /^-(modfile|tags)=/.test(option));
  const own = readFileSync(join(server, '..', 'LICENSE'), 'utf8').trim();
  const text = `${own}\n\n${describeWorks(worksInProgram({ server, environment, choices }))}`;
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-licenses-'));
  const given = join(folder, 'licenses.txt');
  const overlay = join(folder, 'overlay.json');
  writeFileSync(given, text);
  writeFileSync(overlay, JSON.stringify({ Replace: { [join(server, ...embedded)]: given } }));
  return { folder, text, options: [command, `-overlay=${overlay}`, ...options] };
}
