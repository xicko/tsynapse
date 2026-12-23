import { createHash } from 'node:crypto';
import { createReadStream } from 'node:fs';
import { readdir, readFile, stat, writeFile } from 'node:fs/promises';
import { join, relative, sep } from 'node:path';
import { pipeline } from 'node:stream/promises';

import { minimumMacOSOf } from './macos.mjs';
import { signRelease } from './signing.mjs';

export const checksumsName = 'SHA256SUMS';

async function checksumOf(path) {
  const hash = createHash('sha256');
  await pipeline(createReadStream(path), hash);
  return hash.digest('hex');
}

async function describe(folder, { name, os, arch, minimumSystem }) {
  const path = join(folder, name);
  const described = { name, os, arch };
  if (os === 'darwin') {
    described.minimumSystem = minimumMacOSOf(await readFile(path));
    if (minimumSystem && described.minimumSystem !== minimumSystem) {
      throw new Error(`${name} needs macOS ${described.minimumSystem}, not ${minimumSystem}`);
    }
  }
  const { size } = await stat(path);
  return { ...described, sizeBytes: size, sha256: await checksumOf(path) };
}

export async function writeManifest({ folder, version, builtAt, programs, signer }) {
  const described = [];
  for (const program of programs) described.push(await describe(folder, program));
  const signed = signer && signRelease({ version, builtAt, programs: described }, signer);
  const manifest = JSON.stringify({ version, programs: described, ...signed }, null, 2);
  await writeFile(join(folder, 'programs.json'), `${manifest}\n`);
}

export async function writeChecksums(folder) {
  const entries = await readdir(folder, { recursive: true, withFileTypes: true });
  const files = entries
    .filter((entry) => entry.isFile() && entry.name !== checksumsName)
    .map((entry) => relative(folder, join(entry.parentPath, entry.name)).split(sep).join('/'))
    .sort();
  const lines = [];
  for (const file of files) lines.push(`${await checksumOf(join(folder, file))}  ${file}\n`);
  await writeFile(join(folder, checksumsName), lines.join(''));
}

export function archiveOptions(description) {
  return description.includes('bsdtar')
    ? ['--uid', '0', '--gid', '0', '--uname', '', '--gname', '', '--no-xattrs', '--no-mac-metadata']
    : ['--owner=0', '--group=0', '--numeric-owner', '--no-xattrs'];
}
