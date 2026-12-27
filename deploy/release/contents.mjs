import { createHash } from 'node:crypto';
import { createReadStream, createWriteStream } from 'node:fs';
import { readdir, readFile, rm, stat, writeFile } from 'node:fs/promises';
import { extname, join, relative, sep } from 'node:path';
import { pipeline } from 'node:stream/promises';
import { promisify } from 'node:util';
import { brotliCompress, constants, createGzip, gzip } from 'node:zlib';

import { minimumMacOSOf } from './macos.mjs';
import { checkVersion } from './programs.mjs';
import { signRelease } from './signing.mjs';

export const checksumsName = 'SHA256SUMS';

const travelsPacked = /^tsyn-|\.apk$/;
const packedOnTheWeb = new Set(['.css', '.html', '.js', '.json', '.svg', '.ttf', '.wasm']);
const smallestPacked = 1024;
const webPackings = [
  [
    '.br',
    promisify(brotliCompress),
    { params: { [constants.BROTLI_PARAM_QUALITY]: constants.BROTLI_MAX_QUALITY } },
  ],
  ['.gz', promisify(gzip), { level: constants.Z_BEST_COMPRESSION }],
];

async function checksumOf(path) {
  const hash = createHash('sha256');
  await pipeline(createReadStream(path), hash);
  return hash.digest('hex');
}

async function describe(folder, { name, os, arch, minimumSystem }) {
  const described = { name, os, arch };
  if (os === 'darwin') {
    described.minimumSystem = minimumMacOSOf(await readFile(join(folder, name)));
    if (minimumSystem && described.minimumSystem !== minimumSystem) {
      throw new Error(`${name} needs macOS ${described.minimumSystem}, not ${minimumSystem}`);
    }
  }
  return measured(folder, described);
}

async function measured(folder, app) {
  const path = join(folder, app.name);
  const { size } = await stat(path);
  return { ...app, sizeBytes: size, sha256: await checksumOf(path) };
}

export async function writeManifest({ folder, version, builtAt, programs, apps = [], signer }) {
  if (apps.length > 0 && !signer) throw new Error('apps belong only to a signed release');
  const release = { version, programs: [] };
  for (const program of programs) release.programs.push(await describe(folder, program));
  if (apps.length > 0) {
    release.apps = [];
    for (const app of apps) release.apps.push(await measured(folder, app));
  }
  const signed = signer && signRelease({ builtAt, ...release }, signer);
  const keys = signer?.lists?.length > 0 ? signer.lists : undefined;
  const manifest = JSON.stringify({ ...release, ...signed, keys }, null, 2);
  await writeFile(join(folder, 'programs.json'), `${manifest}\n`);
}

export async function nameWebPage(folder, version) {
  const page = join(folder, 'index.html');
  const html = await readFile(page, 'utf8');
  if (!html.includes('</head>')) throw new Error('index.html has no head');
  const name = `<meta name="release" content="${checkVersion(version)}">\n</head>`;
  await writeFile(page, html.replace('</head>', name));
}

export async function packWeb(folder) {
  const entries = await readdir(folder, { recursive: true, withFileTypes: true });
  const pack = async (path) => {
    const content = await readFile(path);
    if (content.length < smallestPacked) return;
    for (const [suffix, compress, options] of webPackings) {
      const packed = await compress(content, options);
      if (packed.length < content.length) await writeFile(`${path}${suffix}`, packed);
    }
  };
  await Promise.all(
    entries
      .filter((entry) => entry.isFile() && packedOnTheWeb.has(extname(entry.name)))
      .map((entry) => pack(join(entry.parentPath, entry.name))),
  );
}

export async function packPrograms(folder) {
  const names = (await readdir(folder)).filter((name) => travelsPacked.test(name));
  const pack = async (path) => {
    await pipeline(
      createReadStream(path),
      createGzip({ level: 9 }),
      createWriteStream(`${path}.gz`),
    );
    await rm(path);
  };
  await Promise.all(names.map((name) => pack(join(folder, name))));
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
