import { createPrivateKey, createPublicKey, generateKeyPairSync, sign } from 'node:crypto';
import { chmod, mkdir, readFile, realpath, stat, writeFile } from 'node:fs/promises';
import { homedir, platform } from 'node:os';
import { isAbsolute, join, relative, resolve } from 'node:path';

const purpose = 'tsynapse release 1\n';
export const keyName = 'signing-key.pem';
const forOthers = 0o077;

export function ownFolder(environment = process.env) {
  return resolve(environment.TSYN_RELEASE_DIR || join(homedir(), '.tsynapse-release'));
}

export async function prepareOwnFolder(folder, repository) {
  if (isInside(folder, repository)) throw new Error(outside(folder));
  await mkdir(folder, { recursive: true, mode: 0o700 });
  if (isInside(await realpath(folder), await realpath(repository)))
    throw new Error(outside(folder));
  return folder;
}

function isInside(path, folder) {
  const way = relative(folder, path);
  return way === '' || (!way.startsWith('..') && !isAbsolute(way));
}

function outside(folder) {
  return `the signing key must stay outside the repository, and ${folder} is inside`;
}

export async function signingKey(folder) {
  const path = join(folder, keyName);
  const { privateKey } = generateKeyPairSync('ed25519');
  const isNew = await writeSecret(path, privateKey.export({ type: 'pkcs8', format: 'pem' }));
  await refuseReadable(path);
  const key = readKey(path, await readFile(path));
  return { key, path, isNew, publicKey: publicKeyOf(key) };
}

export async function refuseReadable(path) {
  const { mode } = await stat(path);
  if (platform() !== 'win32' && mode & forOthers) {
    throw new Error(`other users of this computer may read ${path}. Run: chmod 600 '${path}'`);
  }
}

export async function writeSecret(path, content) {
  try {
    await writeFile(path, content, { flag: 'wx', mode: 0o600, flush: true });
  } catch (error) {
    if (error.code === 'EEXIST') return false;
    throw error;
  }
  await chmod(path, 0o600);
  return true;
}

function readKey(path, content) {
  let key;
  try {
    key = createPrivateKey(content);
  } catch {
    throw new Error(`${path} holds no key`);
  }
  if (key.asymmetricKeyType !== 'ed25519') throw new Error(`${path} holds another kind of key`);
  return key;
}

function publicKeyOf(key) {
  const { x } = createPublicKey(key).export({ format: 'jwk' });
  return Buffer.from(x, 'base64url').toString('base64');
}

export function signRelease(release, { key, publicKey }) {
  const statement = JSON.stringify(release);
  const signature = sign(null, Buffer.from(purpose + statement), key).toString('base64');
  return { statement, signature, publicKey };
}

export function adviceOn(folder) {
  return [
    `New keys sign your releases from now on. They are in ${folder}`,
    'Keep a copy of that folder in a safe place, for example in a password manager, and give it to',
    'nobody. Computers, phones and desktop apps install an update only with these keys. If they are',
    'lost, the install command has to run once more on each computer, and the apps have to be',
    'installed by hand once more. A phone forgets the settings of the app then.',
    'A spare key for your computers also helps when this one is stolen: pnpm release:keys --spare',
  ].join('\n');
}
