import { dirname } from 'node:path';

import { ask } from './ask.mjs';
import { textsIn } from './texts.mjs';

const listed = ['metadata', '--format-version', '1', '--locked', '--filter-platform'];

export function partsOfProgram({ nodes, root }) {
  const needs = new Map(nodes.map(({ id, deps }) => [id, deps]));
  const found = new Set([root]);
  for (const id of found) {
    for (const { pkg, dep_kinds: kinds } of needs.get(id)) {
      if (kinds.some(({ kind }) => kind === null)) found.add(pkg);
    }
  }
  found.delete(root);
  return found;
}

export function worksInDesktop({ folder, triple }) {
  const { packages, resolve } = JSON.parse(ask('cargo', [...listed, triple], { folder }));
  const parts = partsOfProgram(resolve);
  const crates = packages.filter(({ id }) => parts.has(id));
  const [, version] = ask('rustc', ['--version'], { folder }).split(' ');
  const terms = 'MIT OR Apache-2.0';
  return [
    { name: 'Rust', version, terms, source: 'https://www.rust-lang.org', texts: [] },
    ...crates.map((crate) => ({
      name: crate.name,
      version: crate.version,
      terms: crate.license,
      source: `https://crates.io/crates/${crate.name}/${crate.version}`,
      texts: textsIn(dirname(crate.manifest_path)),
    })),
  ];
}
