import { cp, mkdir, rm, writeFile } from 'node:fs/promises';
import { arch, platform } from 'node:os';
import { join } from 'node:path';
import { parseArgs } from 'node:util';

import { commitName } from '../../scripts/commit-name.cjs';
import { markRelease } from '../../scripts/last-release.mjs';
import { withLicenses } from '../../scripts/licenses/go.mjs';
import { forgetOldReleases } from './archives.mjs';
import { buildApps, hasNewKey, planApps, planMacApp, summaryOf } from './apps.mjs';
import {
  archiveOptions,
  nameWebPage,
  packPrograms,
  packWeb,
  writeChecksums,
  writeManifest,
} from './contents.mjs';
import { releaseSigner } from './keys.mjs';
import { checkVersion, goBuild, programs } from './programs.mjs';
import {
  describePublication,
  gatherFiles,
  preparePublication,
  publish as publishFiles,
} from './publish.mjs';
import { root, run } from './run.mjs';
import { checkHost, explainStatus, findHost, installOn, rememberHost } from './server.mjs';
import { adviceOn, ownFolder, prepareOwnFolder } from './signing.mjs';

const releases = join(root, 'deploy', 'dist');
const server = join(root, 'server');
const scripts = ['hub.sh', 'backups.sh', 'image.sh', 'macos.sh'];
const shipped = ['compose.yml', 'image.conf', ...scripts];

function refuseUncommitted() {
  const changes = run('git', ['status', '--porcelain'], { read: true });
  if (changes)
    throw new Error(`commit everything first, a release belongs to a commit:\n${changes}`);
}

function installPackages() {
  run('pnpm', ['install', '--frozen-lockfile', '--prefer-offline']);
}

async function buildPrograms(folder, version, builtAt) {
  for (const program of programs) {
    console.log(`build ${program.name}`);
    const { command, environment } = await goBuild({ program, version, builtAt, server, folder });
    const licensed = withLicenses(command, { server, environment });
    run('go', licensed.options, { folder: server, environment });
    await rm(licensed.folder, { recursive: true });
  }
  checkOwnProgram(folder, version);
}

function checkOwnProgram(folder, version) {
  const processor = { x64: 'amd64', arm64: 'arm64' }[arch()];
  const own = programs.find(({ os, arch: built }) => os === platform() && built === processor);
  if (!own) return;
  const answer = run(join(folder, own.name), ['version'], { read: true });
  if (answer !== version) throw new Error(`${own.name} says that it is ${answer}`);
  const licenses = run(join(folder, own.name), ['licenses'], { read: true });
  if (!licenses.includes('tailscale.com')) {
    throw new Error(`${own.name} does not contain the licenses of its libraries`);
  }
}

async function build({ version, signer, plan, onlyMacos, isPublished }) {
  const builtAt = Math.floor(Date.now() / 1000);
  const name = onlyMacos ? `tsynapse-macos-${version}` : `tsynapse-${version}`;
  const folder = join(releases, name);
  await rm(folder, { recursive: true, force: true });
  const given = join(folder, 'programs');
  await mkdir(given, { recursive: true });

  if (!onlyMacos) {
    run('pnpm', ['turbo', 'run', 'build', '--filter=@tsynapse/mobile']);
    await cp(join(root, 'apps', 'mobile', 'dist'), join(folder, 'web'), { recursive: true });
    await nameWebPage(join(folder, 'web'), version);
    await packWeb(join(folder, 'web'));
    await buildPrograms(given, version, builtAt);
  }
  const apps = await buildApps(plan, { version, builtAt, folder: given });
  const built = onlyMacos ? [] : programs;
  await writeManifest({ folder: given, version, builtAt, programs: built, apps, signer });
  await packPrograms(given);
  for (const file of onlyMacos ? scripts : shipped)
    await cp(join(root, 'deploy', file), join(folder, file));
  await writeFile(join(folder, 'VERSION'), `${version}\n`);
  await writeChecksums(folder);

  const archive = `${folder}.tar.gz`;
  const plain = archiveOptions(run('tar', ['--version'], { read: true }));
  run('tar', [...plain, '-czf', archive, '-C', releases, name]);
  const online =
    isPublished &&
    (await gatherFiles({
      ...{ programs: given, archive, version, signer },
      folder: join(releases, `github-${version}`),
    }));
  await rm(folder, { recursive: true });
  const forgotten = await forgetOldReleases(releases);
  if (forgotten.length > 0) console.log(`removed older releases: ${forgotten.join(', ')}`);
  return { archive, online };
}

function tellMark(mark, version) {
  if (mark) console.log(`Git on this computer marks this commit as ${mark}`);
  else console.error(`release: Git could not mark ${version}, so pnpm check:contract misses it`);
}

async function release({ version, install, host: named, unsigned, desktop, ...options }) {
  const { publish, 'dry-run': isTrial } = options;
  if (named !== undefined && !install) throw new Error('--host belongs to --install');
  if (isTrial && !publish) throw new Error('--dry-run belongs to --publish');
  refuseUncommitted();
  const repository =
    publish && (await preparePublication({ isTrial, unsigned, onlyMacos: options['only-macos'] }));
  const own = ownFolder();
  if (install || !unsigned) await prepareOwnFolder(own, root);
  const signer = unsigned ? undefined : await releaseSigner(own);
  const withoutAndroid = options['without-android'];
  const onlyMacos = options['only-macos'];
  const plan = onlyMacos
    ? await planMacApp({ own, unsigned })
    : await planApps({ own, unsigned, withoutAndroid, desktop });
  const advice = (signer?.isNew || hasNewKey(plan)) && adviceOn(own);
  if (advice) console.log(`${advice}\n`);
  const host = install && (await findHost({ named, folder: own }));
  if (host) checkHost(host);
  if (named) await rememberHost(own, host);

  const chosen = checkVersion(version ?? commitName() ?? '');
  console.log(`release ${chosen}\n${summaryOf(plan)}\n`);
  installPackages();
  const { archive, online } = await build({
    ...{ version: chosen, signer, plan, onlyMacos },
    isPublished: Boolean(publish),
  });
  if (advice) console.log(`\n${advice}`);
  console.log(`\n${summaryOf(plan)}\n\n${archive}`);
  if (online) {
    const publication = { repository, version: chosen, folder: online };
    console.log(`\n${await (isTrial ? describePublication : publishFiles)(publication)}`);
  }
  if (!host) return 0;
  const status = await installOn(host, archive);
  if (status !== 0) console.error(`release: ${explainStatus(host, status)}`);
  else if (!onlyMacos) tellMark(markRelease(root, chosen), chosen);
  return status;
}

try {
  const { values } = parseArgs({
    options: {
      version: { type: 'string' },
      install: { type: 'boolean' },
      host: { type: 'string' },
      unsigned: { type: 'boolean' },
      desktop: { type: 'boolean' },
      'without-android': { type: 'boolean' },
      'only-macos': { type: 'boolean' },
      publish: { type: 'boolean' },
      'dry-run': { type: 'boolean' },
    },
  });
  process.exitCode = await release(values);
} catch (error) {
  console.error(`release: ${error.message}`);
  process.exitCode = 1;
}
