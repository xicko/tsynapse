import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync } from 'node:fs';
import { copyFile, mkdir, mkdtemp, readdir, readFile, rename, rm } from 'node:fs/promises';
import { availableParallelism, tmpdir } from 'node:os';
import { join } from 'node:path';

import { cachesFolder } from '../../../../scripts/caches.mjs';

export const source = {
  address: 'https://github.com/facebook/hermes',
  version: '260318099.0.5',
  commit: '9a115f15785851f4ff2747ebb090ddd066fc8ad2',
};

const program = 'run-in-hermes';
const ownFiles = ['CMakeLists.txt', 'host.cpp'];
const lastLines = 20;

function run(command, options, folder) {
  const { status, stdout, stderr, error } = spawnSync(command, options, {
    cwd: folder,
    encoding: 'utf8',
    maxBuffer: Infinity,
  });
  if (error) throw new Error(`${command} could not be started: ${error.message}`);
  if (status === 0) return;
  const said = `${stdout}${stderr}`.trim().split('\n').slice(-lastLines).join('\n');
  throw new Error(`${command} ${options[0]} failed:\n${said}`);
}

async function findBuilder(sdk) {
  const versions = sdk ? join(sdk, 'cmake') : '';
  if (!existsSync(versions)) return { cmake: 'cmake', options: [] };
  const found = await readdir(versions);
  const newest = found
    .sort((one, other) => one.localeCompare(other, 'en', { numeric: true }))
    .map((version) => join(versions, version, 'bin'))
    .findLast((folder) => existsSync(join(folder, 'ninja')));
  if (!newest) return { cmake: 'cmake', options: [] };
  const ninja = `-DCMAKE_MAKE_PROGRAM=${join(newest, 'ninja')}`;
  return { cmake: join(newest, 'cmake'), options: ['-G', 'Ninja', ninja] };
}

async function build(folder, { cmake, options }) {
  if (spawnSync(cmake, ['--version']).error) {
    throw new Error(
      'cmake is not installed. On Debian and Ubuntu: sudo apt install build-essential cmake libicu-dev',
    );
  }
  const engine = join(folder, 'engine');
  await mkdir(engine);
  run('git', ['init', '--quiet'], engine);
  run('git', ['fetch', '--quiet', '--depth', '1', source.address, source.commit], engine);
  run('git', ['checkout', '--quiet', source.commit], engine);
  for (const name of ownFiles) await copyFile(join(import.meta.dirname, name), join(folder, name));
  run(cmake, ['-S', '.', '-B', 'build', '-DCMAKE_BUILD_TYPE=Release', ...options], folder);
  const helpers = String(Math.ceil(availableParallelism() / 2));
  run(cmake, ['--build', 'build', '--target', program, '--parallel', helpers], folder);
  return join(folder, 'build', program);
}

export async function findEngine({
  sdk = process.env.ANDROID_HOME,
  caches = cachesFolder(),
  make = build,
} = {}) {
  const key = createHash('sha256').update(source.commit);
  for (const name of ownFiles) key.update(await readFile(join(import.meta.dirname, name)));
  const cached = join(caches, 'tsynapse', `${program}-${key.digest('hex').slice(0, 12)}`);
  if (spawnSync(cached).status === 0) return cached;

  console.log(`build Hermes ${source.version}, once on this computer and for some minutes`);
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-hermes-'));
  try {
    const built = await make(folder, await findBuilder(sdk));
    await mkdir(join(caches, 'tsynapse'), { recursive: true });
    const unfinished = `${cached}.${process.pid}`;
    await copyFile(built, unfinished);
    await rename(unfinished, cached);
  } finally {
    await rm(folder, { recursive: true, force: true });
  }
  return cached;
}
