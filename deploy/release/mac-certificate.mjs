import { randomBytes, X509Certificate } from 'node:crypto';
import { existsSync } from 'node:fs';
import { chmod, mkdtemp, readFile, rename, rm, writeFile } from 'node:fs/promises';
import { platform, tmpdir } from 'node:os';
import { join } from 'node:path';

import { run } from './run.mjs';
import { refuseReadable } from './signing.mjs';

const fileName = 'mac-certificate.pem';
const keychainName = 'tsynapse-release.keychain-db';
const daysValid = 30 * 365;
const openssl = '/usr/bin/openssl';

const request = `[req]
distinguished_name = subject
x509_extensions = extensions
prompt = no
[subject]
CN = tsynapse desktop
[extensions]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = critical, codeSigning
`;

export async function macCertificate(folder) {
  if (platform() !== 'darwin') return undefined;
  const path = join(folder, fileName);
  const isNew = !existsSync(path);
  if (isNew) await createCertificate(path);
  await refuseReadable(path);
  const { fingerprint } = new X509Certificate(await readFile(path));
  return { path, isNew, identity: fingerprint.replaceAll(':', '') };
}

async function createCertificate(path) {
  await inOwnFolder(async (folder) => {
    const [settings, key, certificate] = ['request', 'key', 'certificate'].map((name) =>
      join(folder, name),
    );
    await writeFile(settings, request);
    const made = ['-newkey', 'rsa:3072', '-nodes', '-keyout', key, '-out', certificate];
    const options = ['req', '-x509', '-sha256', '-days', String(daysValid), '-config', settings];
    run(openssl, [...options, ...made]);
    const unfinished = `${path}.new`;
    const both = Buffer.concat([await readFile(key), await readFile(certificate)]);
    await writeFile(unfinished, both, { mode: 0o600, flush: true });
    await chmod(unfinished, 0o600);
    await rename(unfinished, path);
  });
}

export async function withMacCertificate(certificate, sign) {
  await inOwnFolder(async (folder) => {
    const keychain = join(folder, keychainName);
    const password = randomBytes(24).toString('hex');
    const before = searchList().filter((path) => !path.endsWith(keychainName));
    try {
      security('create-keychain', '-p', password, keychain);
      security('unlock-keychain', '-p', password, keychain);
      security('set-keychain-settings', keychain);
      security('import', certificate.path, '-k', keychain, '-T', '/usr/bin/codesign');
      const tools = ['-S', 'apple-tool:,apple:', '-s', '-k', password];
      security('set-key-partition-list', ...tools, keychain);
      security('list-keychains', '-d', 'user', '-s', ...before, keychain);
      await sign();
    } finally {
      security('list-keychains', '-d', 'user', '-s', ...before);
      if (existsSync(keychain)) security('delete-keychain', keychain);
    }
  });
}

function searchList() {
  const listed = security('list-keychains', '-d', 'user');
  return [...listed.matchAll(/"(.+)"/g)].map(([, path]) => path);
}

function security(...options) {
  return run('/usr/bin/security', options, { read: true });
}

async function inOwnFolder(work) {
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-certificate-'));
  try {
    await work(folder);
  } finally {
    await rm(folder, { recursive: true, force: true });
  }
}
