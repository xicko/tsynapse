import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { generateKeyPairSync } from 'node:crypto';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { fillScript, findRepository, refusePrivate } from './publish.mjs';
import { sshKey, sshSignature } from './ssh-signature.mjs';

function makeKey() {
  const { privateKey, publicKey } = generateKeyPairSync('ed25519');
  const { x } = publicKey.export({ format: 'jwk' });
  return { key: privateKey, publicKey: Buffer.from(x, 'base64url').toString('base64') };
}

test('ssh-keygen accepts the signature of the maker, and of nobody else', (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-signature-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const [maker, stranger] = [makeKey(), makeKey()];
  const path = (name) => join(folder, name);
  writeFileSync(path('signers'), `tsynapse ${sshKey(maker.publicKey)}\n`);
  const verify = (content, purpose) => {
    const about = ['-f', path('signers'), '-I', 'tsynapse', '-n', purpose, '-s', path('list.sig')];
    return spawnSync('ssh-keygen', ['-Y', 'verify', ...about], { input: content }).status;
  };
  const list = 'a list of files\n';
  const purpose = 'tsynapse-release';
  writeFileSync(path('list.sig'), sshSignature(list, { ...maker, purpose }));
  assert.equal(verify(list, purpose), 0);
  assert.notEqual(verify(`${list}and one more\n`, purpose), 0);
  assert.notEqual(verify(list, 'something-else'), 0);
  writeFileSync(path('list.sig'), sshSignature(list, { ...stranger, purpose }));
  assert.notEqual(verify(list, purpose), 0);
});

test('the script gets its version and every key that may sign', () => {
  const [first, spare] = [makeKey().publicKey, makeKey().publicKey];
  const source = "#!/bin/sh\nversion=''\nsigners=''\nmakers=''\nmain\n";
  const filled = fillScript(source, { version: '1.2', keys: [first, spare] });
  const signers = `${sshKey(first)}\n${sshKey(spare)}`;
  assert.equal(
    filled,
    `#!/bin/sh\nversion='1.2'\nsigners='${signers}'\nmakers='${first} ${spare}'\nmain\n`,
  );
  assert.throws(() => fillScript(filled, { version: '1.3', keys: [first] }), /has no version/);
});

test('nothing goes to a repository that is not public', () => {
  const answering = (visibility) => () =>
    JSON.stringify({ nameWithOwner: 'somebody/tsynapse', visibility });
  assert.doesNotThrow(() => refusePrivate(findRepository(answering('PUBLIC'))));
  for (const visibility of ['PRIVATE', 'INTERNAL', undefined]) {
    assert.throws(
      () => refusePrivate(findRepository(answering(visibility))),
      /somebody\/tsynapse is not public.+Nothing was built and nothing was published/,
    );
  }
});
