import { createPublicKey, sign, verify } from 'node:crypto';
import { access, readFile, rename, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

import { keyName, prepareOwnFolder, signingKey } from './signing.mjs';

const purpose = 'tsynapse release keys 1\n';
const listsName = 'release-keys.json';
const mostKeys = 8;

export function spareFolder(own) {
  return `${own}-spare`;
}

export function shortName(publicKey) {
  return publicKey.slice(0, 8);
}

export function newestKeys(lists) {
  return lists.length === 0 ? [] : JSON.parse(lists.at(-1).statement).keys;
}

export async function readLists(folder) {
  const path = join(folder, listsName);
  let content;
  try {
    content = await readFile(path, 'utf8');
  } catch (error) {
    if (error.code === 'ENOENT') return [];
    throw error;
  }
  if (!holdsLists(content)) {
    throw new Error(
      `${path} is damaged. Take the copy beside your spare key, or "keys" in the programs.json of your last release`,
    );
  }
  return JSON.parse(content);
}

function holdsLists(content) {
  try {
    let before;
    for (const list of JSON.parse(content)) {
      const { number, keys } = JSON.parse(list.statement);
      const signers = before?.keys ?? keys;
      if (number <= (before?.number ?? 0) || !signers.some((key) => isSignedBy(list, key))) {
        return false;
      }
      before = { number, keys };
    }
    return before !== undefined;
  } catch {
    return false;
  }
}

function isSignedBy({ statement, signature }, publicKey) {
  const x = Buffer.from(publicKey, 'base64').toString('base64url');
  const key = createPublicKey({ key: { kty: 'OKP', crv: 'Ed25519', x }, format: 'jwk' });
  return verify(null, Buffer.from(purpose + statement), key, Buffer.from(signature, 'base64'));
}

export async function releaseSigner(folder) {
  const lists = await readLists(folder);
  if (lists.length > 0 && !(await isThere(join(folder, keyName)))) {
    throw new Error(
      `the key that signs your releases is gone. Copy ${keyName} of your spare key to ${folder}`,
    );
  }
  const signer = await signingKey(folder);
  if (lists.length > 0 && !newestKeys(lists).includes(signer.publicKey)) {
    throw new Error(
      `your computers do not know the key ${shortName(signer.publicKey)} in ${signer.path}. ` +
        `They know ${newestKeys(lists).map(shortName).join(' and ')}`,
    );
  }
  return { ...signer, lists };
}

async function isThere(path) {
  return access(path).then(
    () => true,
    () => false,
  );
}

async function existingSigner(folder) {
  const hasKey = await isThere(join(folder, keyName));
  if (!hasKey && (await readLists(folder)).length === 0) {
    throw new Error('there is no key yet. The first pnpm release makes it');
  }
  return releaseSigner(folder);
}

export async function knownKeys(own) {
  const { publicKey, lists } = await existingSigner(own);
  return { signing: publicKey, keys: lists.length === 0 ? [publicKey] : newestKeys(lists) };
}

export async function addSpare(own, repository) {
  const signer = await existingSigner(own);
  const keys = signer.lists.length === 0 ? [signer.publicKey] : newestKeys(signer.lists);
  const folder = spareFolder(own);
  if (keys.length >= mostKeys && !(await isThere(join(folder, keyName)))) {
    throw new Error(`a list has at most ${mostKeys} keys. Drop one first`);
  }
  await prepareOwnFolder(folder, repository);
  const spare = await signingKey(folder);
  const isNew = !keys.includes(spare.publicKey);
  const lists = isNew ? withNext(signer, [...keys, spare.publicKey]) : signer.lists;
  await writeLists(folder, lists);
  if (isNew) await writeLists(own, lists);
  return { folder, isNew, publicKey: spare.publicKey };
}

export async function dropKey(own, start) {
  const signer = await existingSigner(own);
  const keys = newestKeys(signer.lists);
  const meant = keys.filter((key) => start !== '' && key.startsWith(start));
  if (meant.length !== 1) {
    const known = keys.map(shortName).join(', ') || 'only the one that signs';
    throw new Error(`${start || 'nothing'} names ${meant.length} keys. There are: ${known}`);
  }
  if (meant[0] === signer.publicKey) {
    throw new Error(
      `${shortName(signer.publicKey)} signs your releases. Copy ${keyName} of your spare key to ${own} first`,
    );
  }
  await writeLists(
    own,
    withNext(
      signer,
      keys.filter((key) => key !== meant[0]),
    ),
  );
  return meant[0];
}

function withNext({ key, lists }, keys) {
  const last = lists.length === 0 ? 0 : JSON.parse(lists.at(-1).statement).number;
  const number = Math.max(last + 1, Math.floor(Date.now() / 1000));
  const statement = JSON.stringify({ number, keys });
  const signature = sign(null, Buffer.from(purpose + statement), key).toString('base64');
  return [...lists, { statement, signature }];
}

async function writeLists(folder, lists) {
  const path = join(folder, listsName);
  await writeFile(`${path}.new`, `${JSON.stringify(lists, null, 2)}\n`, { flush: true });
  await rename(`${path}.new`, path);
}
