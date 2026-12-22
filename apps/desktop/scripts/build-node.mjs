import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

import { nodeBuild, targetTriple } from './targets.mjs';

const triple = targetTriple({
  environment: process.env,
  platform: process.platform,
  arch: process.arch,
});
const binaries = fileURLToPath(new URL('../src-tauri/binaries', import.meta.url));
const build = nodeBuild(triple, binaries);

console.log(`build tsyn for ${triple}`);
const { status, error } = spawnSync('go', build.arguments, {
  cwd: fileURLToPath(new URL('../../../server', import.meta.url)),
  env: { ...process.env, ...build.environment },
  stdio: 'inherit',
});
if (error) console.error(`go could not be started: ${error.message}`);
process.exit(status ?? 1);
