import { existsSync } from 'node:fs';
import { join } from 'node:path';

import { ask } from './ask.mjs';
import { textsIn } from './texts.mjs';

const foldersWithMore = { 'pdfjs-dist': ['wasm'] };
const listed = ['--filter', '@tsynapse/mobile...', 'licenses', 'list', '--prod', '--json'];

export function worksInApps(root) {
  const packages = Object.values(JSON.parse(ask('pnpm', listed, { folder: root }))).flat();
  return packages.flatMap(({ name, versions, paths, license }) =>
    versions.map((version, index) => ({
      name,
      version,
      terms: license,
      source: `https://www.npmjs.com/package/${name}/v/${version}`,
      texts: existsSync(paths[index] ?? '')
        ? ['', ...(foldersWithMore[name] ?? [])].flatMap((folder) =>
            textsIn(join(paths[index], folder)),
          )
        : [],
    })),
  );
}
