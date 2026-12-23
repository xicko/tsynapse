import { spawnSync } from 'node:child_process';
import { cp, mkdir, rm, writeFile } from 'node:fs/promises';
import { arch, platform } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

import { archiveOptions, writeChecksums, writeManifest } from './contents.mjs';
import { checkVersion, goBuild, programs } from './programs.mjs';
import { checkHost, explainStatus, findHost, installOn, rememberHost } from './server.mjs';
import { adviceOn, ownFolder, prepareOwnFolder, signingKey } from './signing.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const releases = join(root, 'deploy', 'dist');
const server = join(root, 'server');
const shipped = ['compose.yml', 'Dockerfile', 'hub.sh', 'backups.sh'];

function run(command, options, { folder = root, environment = {}, read = false } = {}) {
  const { status, stdout, error } = spawnSync(command, options, {
    cwd: folder,
    env: { ...process.env, ...environment },
    encoding: 'utf8',
    stdio: ['ignore', read ? 'pipe' : 'inherit', 'inherit'],
  });
  if (error) throw new Error(`${command} could not be started: ${error.message}`);
  if (status !== 0) throw new Error(`${command} ${options[0]} failed`);
  return stdout?.trim();
}

function versionOfCommit() {
  return run(
    'git',
    ['log', '-1', '--format=%cd-%h', '--date=format-local:%Y-%m-%d', '--abbrev=12'],
    {
      environment: { TZ: 'UTC' },
      read: true,
    },
  );
}

function refuseUncommitted() {
  const changes = run('git', ['status', '--porcelain'], { read: true });
  if (changes)
    throw new Error(`commit everything first, a release belongs to a commit:\n${changes}`);
}

async function buildPrograms(folder, version, signer) {
  const builtAt = Math.floor(Date.now() / 1000);
  for (const program of programs) {
    console.log(`build ${program.name}`);
    const { command, environment } = await goBuild({ program, version, builtAt, server, folder });
    run('go', command, { folder: server, environment });
  }
  checkOwnProgram(folder, version);
  await writeManifest({ folder, version, builtAt, programs, signer });
}

function checkOwnProgram(folder, version) {
  const processor = { x64: 'amd64', arm64: 'arm64' }[arch()];
  const own = programs.find(({ os, arch: built }) => os === platform() && built === processor);
  if (!own) return;
  const answer = run(join(folder, own.name), ['version'], { read: true });
  if (answer !== version) throw new Error(`${own.name} says that it is ${answer}`);
}

async function build(version, signer) {
  const name = `tsynapse-${version}`;
  const folder = join(releases, name);
  await rm(folder, { recursive: true, force: true });
  await mkdir(join(folder, 'programs'), { recursive: true });

  run('pnpm', ['turbo', 'run', 'build', '--filter=@tsynapse/mobile']);
  await cp(join(root, 'apps', 'mobile', 'dist'), join(folder, 'web'), { recursive: true });
  await buildPrograms(join(folder, 'programs'), version, signer);
  for (const file of shipped) await cp(join(root, 'deploy', file), join(folder, file));
  await writeFile(join(folder, 'VERSION'), `${version}\n`);
  await writeChecksums(folder);

  const archive = `${folder}.tar.gz`;
  const plain = archiveOptions(run('tar', ['--version'], { read: true }));
  run('tar', [...plain, '-czf', archive, '-C', releases, name]);
  await rm(folder, { recursive: true });
  return archive;
}

async function release({ version, install, host: named, unsigned }) {
  if (named !== undefined && !install) throw new Error('--host belongs to --install');
  refuseUncommitted();
  const own = ownFolder();
  if (install || !unsigned) await prepareOwnFolder(own, root);
  const signer = unsigned ? undefined : await signingKey(own);
  if (signer?.isNew) console.log(`${adviceOn(signer)}\n`);
  const host = install && (await findHost({ named, folder: own }));
  if (host) checkHost(host);
  if (named) await rememberHost(own, host);

  const archive = await build(checkVersion(version ?? versionOfCommit()), signer);
  if (signer?.isNew) console.log(`\n${adviceOn(signer)}`);
  console.log(`\n${archive}`);
  if (!host) return 0;
  const status = await installOn(host, archive);
  if (status !== 0) console.error(`release: ${explainStatus(host, status)}`);
  return status;
}

try {
  const { values } = parseArgs({
    options: {
      version: { type: 'string' },
      install: { type: 'boolean' },
      host: { type: 'string' },
      unsigned: { type: 'boolean' },
    },
  });
  process.exitCode = await release(values);
} catch (error) {
  console.error(`release: ${error.message}`);
  process.exitCode = 1;
}
