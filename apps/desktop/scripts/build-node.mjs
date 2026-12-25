import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { commitName } from '../../../scripts/commit-name.cjs';
import { withLicenses } from '../../../scripts/licenses/go.mjs';
import { checkMinimum } from './minimum.mjs';
import { isForMac, nodeBuild, releaseOf, targetTriple } from './targets.mjs';

const triple = targetTriple({
  environment: process.env,
  platform: process.platform,
  arch: process.arch,
});
const server = fileURLToPath(new URL('../../../server', import.meta.url));
const binaries = fileURLToPath(new URL('../src-tauri/binaries', import.meta.url));
const release = releaseOf(process.env, commitName);
const monterey = readFileSync(join(server, 'monterey', 'go.mod'), 'utf8');
const build = nodeBuild(triple, binaries, monterey, release);

mkdirSync(binaries, { recursive: true });
writeFileSync(join(binaries, 'release'), release?.name ?? '');

console.log(`build tsyn for ${triple}`);
const licensed = withLicenses(build.arguments, { server, environment: build.environment });
const { status, error } = spawnSync('go', licensed.options, {
  cwd: server,
  env: { ...process.env, ...build.environment },
  stdio: 'inherit',
});
rmSync(licensed.folder, { recursive: true });
if (error) console.error(`go could not be started: ${error.message}`);
if (status !== 0) process.exit(status ?? 1);
if (isForMac(triple)) process.exit(checkMinimum([build.output]));
