import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { commitName } from '../../../scripts/commit-name.cjs';
import { licensesOfApp } from '../../../scripts/licenses/app.mjs';
import { worksInDesktop } from '../../../scripts/licenses/cargo.mjs';
import { withLicenses } from '../../../scripts/licenses/go.mjs';
import { checkMinimum } from './minimum.mjs';
import { isForMac, nodeBuild, releaseOf, targetTriple } from './targets.mjs';

const triple = targetTriple({
  environment: process.env,
  platform: process.platform,
  arch: process.arch,
});
const root = fileURLToPath(new URL('../../..', import.meta.url));
const server = join(root, 'server');
const crate = fileURLToPath(new URL('../src-tauri', import.meta.url));
const binaries = join(crate, 'binaries');
const release = releaseOf(process.env, commitName);
const monterey = readFileSync(join(server, 'monterey', 'go.mod'), 'utf8');
const build = nodeBuild(triple, binaries, monterey, release);

mkdirSync(binaries, { recursive: true });
writeFileSync(join(binaries, 'release'), release?.name ?? '');
const parts = worksInDesktop({ folder: crate, triple });
writeFileSync(join(binaries, 'licenses.txt'), licensesOfApp(root, parts));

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
