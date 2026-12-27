import { spawnSync } from 'node:child_process';
import { mkdtemp, rm } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { findEngine } from './hermes/engine.mjs';
import { loadPages } from './hermes/pages.mjs';

const helpers = '4';
const mobile = join(import.meta.dirname, '..');
const ofApp = createRequire(join(mobile, 'package.json'));
const entry = ofApp.resolve(ofApp('./package.json').main);

function makeBundle(folder) {
  const bundle = join(folder, 'index.android.bundle');
  const map = `${bundle}.map`;
  const options = [
    ...['export:embed', '--platform', 'android', '--dev', 'false', '--minify', 'false'],
    ...['--max-workers', helpers],
    ...['--entry-file', entry, '--bundle-output', bundle, '--sourcemap-output', map],
  ];
  const { status, error } = spawnSync('expo', options, { cwd: mobile, stdio: 'inherit' });
  if (error) throw error;
  if (status !== 0) throw new Error('expo could not make the bundle for Android');
  return { bundle, map };
}

const folder = await mkdtemp(join(tmpdir(), 'tsynapse-pages-'));
try {
  const engine = await findEngine();
  const { pages, modules, problems } = await loadPages({ engine, ...makeBundle(folder) });
  for (const problem of problems) console.error(problem);
  if (problems.length > 0) process.exitCode = 1;
  else console.log(`Hermes loads ${pages} pages with ${modules} files`);
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
} finally {
  await rm(folder, { recursive: true, force: true });
}
