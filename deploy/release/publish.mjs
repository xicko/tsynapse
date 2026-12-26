import { spawnSync } from 'node:child_process';
import { chmod, copyFile, mkdir, readdir, readFile, rm, stat, writeFile } from 'node:fs/promises';
import { basename, join } from 'node:path';

import { checksumsName, writeChecksums } from './contents.mjs';
import { newestKeys } from './keys.mjs';
import { root, run } from './run.mjs';
import { sshKey, sshSignature } from './ssh-signature.mjs';

const purpose = 'tsynapse-release';
const scriptName = 'install.sh';
const unfilled = (name) => `\n${name}=''\n`;

function askGitHub(options) {
  const { status, stdout, stderr, error } = spawnSync('gh', options, {
    cwd: root,
    encoding: 'utf8',
  });
  if (error?.code === 'ENOENT') {
    throw new Error('--publish needs the program of GitHub: https://cli.github.com');
  }
  if (error || status !== 0)
    throw new Error(`gh ${options[0]}: ${error?.message ?? stderr.trim()}`);
  return stdout.trim();
}

export function findRepository(ask = askGitHub) {
  const { nameWithOwner, visibility } = JSON.parse(
    ask(['repo', 'view', '--json', 'nameWithOwner,visibility']),
  );
  return { name: nameWithOwner, isPublic: visibility === 'PUBLIC' };
}

export function refusePrivate({ name, isPublic }) {
  if (isPublic) return;
  throw new Error(
    `${name} is not public, so nobody could download a release from there. Nothing was built and ` +
      'nothing was published. --publish --dry-run shows what would be there',
  );
}

export function fillScript(source, { version, builtAt, keys }) {
  const values = {
    version,
    built: builtAt,
    signers: keys.map(sshKey).join('\n'),
    makers: keys.join(' '),
  };
  return Object.entries(values).reduce((script, [name, value]) => {
    if (script.split(unfilled(name)).length !== 2) throw new Error(`${scriptName} has no ${name}`);
    return script.replace(unfilled(name), () => `\n${name}='${value}'\n`);
  }, source);
}

export async function gatherFiles({ programs, archive, folder, version, signer }) {
  await rm(folder, { recursive: true, force: true });
  await mkdir(folder, { recursive: true });
  for (const name of await readdir(programs))
    await copyFile(join(programs, name), join(folder, name));
  await copyFile(archive, join(folder, basename(archive)));
  const keys = signer.lists.length === 0 ? [signer.publicKey] : newestKeys(signer.lists);
  const source = await readFile(join(root, scriptName), 'utf8');
  const { statement } = JSON.parse(await readFile(join(programs, 'programs.json'), 'utf8'));
  const { builtAt } = JSON.parse(statement);
  await writeFile(join(folder, scriptName), fillScript(source, { version, builtAt, keys }));
  await chmod(join(folder, scriptName), 0o755);
  await writeChecksums(folder);
  const list = await readFile(join(folder, checksumsName));
  await writeFile(join(folder, `${checksumsName}.sig`), sshSignature(list, { ...signer, purpose }));
  return folder;
}

function sizeOf(bytes) {
  return bytes < 1e5 ? `${(bytes / 1e3).toFixed(1)} kB` : `${(bytes / 1e6).toFixed(1)} MB`;
}

async function describeFiles(folder) {
  const lines = [];
  for (const name of (await readdir(folder)).sort()) {
    const { size } = await stat(join(folder, name));
    lines.push(`  ${sizeOf(size).padStart(9)}  ${name}`);
  }
  return lines.join('\n');
}

export async function describePublication({ repository, version, folder }) {
  const page = `https://github.com/${repository.name}/releases`;
  return [
    `GitHub would get the release v${version} in ${repository.name}, for everybody to download:`,
    await describeFiles(folder),
    `The same files are in ${folder}`,
    'Then this command would install tsynapse:',
    `  curl -fsSL ${page}/latest/download/${scriptName} | sh`,
    repository.isPublic
      ? 'Nothing was published.'
      : 'Nothing was published. Without --dry-run this is refused, because the repository is not public.',
  ].join('\n');
}

function refuseUnpushed() {
  run('git', ['fetch', '--quiet', 'origin', 'main']);
  const { status } = spawnSync('git', ['merge-base', '--is-ancestor', 'HEAD', 'origin/main'], {
    cwd: root,
  });
  if (status !== 0)
    throw new Error('a release is published only from a commit that is on main at GitHub');
}

export async function preparePublication({ isTrial, unsigned, onlyMacos }) {
  if (unsigned || onlyMacos) throw new Error('--publish needs a whole and signed release');
  const repository = findRepository();
  if (!isTrial) {
    refusePrivate(repository);
    refuseUnpushed();
  }
  return repository;
}

export async function publish({ repository, version, folder }) {
  const files = (await readdir(folder)).sort().map((name) => join(folder, name));
  const commit = run('git', ['rev-parse', 'HEAD'], { read: true });
  refusePrivate(findRepository());
  const about = ['--repo', repository.name, '--target', commit, '--title', version];
  return askGitHub(['release', 'create', `v${version}`, ...files, ...about, '--generate-notes']);
}
