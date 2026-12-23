import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { checkMinimum } from './minimum.mjs';
import { isForMac, nodeBuild, targetTriple } from './targets.mjs';

const triple = targetTriple({
  environment: process.env,
  platform: process.platform,
  arch: process.arch,
});
const server = fileURLToPath(new URL('../../../server', import.meta.url));
const binaries = fileURLToPath(new URL('../src-tauri/binaries', import.meta.url));
const build = nodeBuild(triple, binaries, readFileSync(`${server}/monterey/go.mod`, 'utf8'));

console.log(`build tsyn for ${triple}`);
const { status, error } = spawnSync('go', build.arguments, {
  cwd: server,
  env: { ...process.env, ...build.environment },
  stdio: 'inherit',
});
if (error) console.error(`go could not be started: ${error.message}`);
if (status !== 0) process.exit(status ?? 1);
if (isForMac(triple)) process.exit(checkMinimum([build.output]));
