import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  cpSync,
  existsSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  renameSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { writeManifest } from './contents.mjs';
import { addSpare, dropKey, knownKeys, newestKeys, readLists, releaseSigner } from './keys.mjs';
import { signingKey } from './signing.mjs';

const command = fileURLToPath(new URL('keys-command.mjs', import.meta.url));
const repository = fileURLToPath(new URL('../..', import.meta.url));

function ownFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-keys-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return join(folder, 'own');
}

function releaseKeys(own, ...options) {
  const { status, stdout, stderr } = spawnSync(process.execPath, [command, ...options], {
    env: { ...process.env, TSYN_RELEASE_DIR: own },
    encoding: 'utf8',
  });
  return { status, output: stdout + stderr };
}

async function withSpare(t) {
  const own = ownFor(t);
  assert.equal(releaseKeys(own).status, 1);
  const first = await signingKey(own);
  const made = releaseKeys(own, '--spare');
  assert.equal(made.status, 0, made.output);
  return { own, spare: `${own}-spare`, first: first.publicKey };
}

test('without a key nothing is made', (t) => {
  const own = ownFor(t);
  for (const options of [[], ['--spare'], ['--drop', 'abc']]) {
    const { status, output } = releaseKeys(own, ...options);
    assert.equal(status, 1);
    assert.match(output, /no key yet/);
  }
  assert.deepEqual(readdirSync(own), []);
  assert.ok(!existsSync(`${own}-spare`));
});

test('a spare key gets a list with both, and a second run makes no other one', async (t) => {
  const { own, spare, first } = await withSpare(t);
  const second = (await signingKey(spare)).publicKey;
  assert.deepEqual(newestKeys(await readLists(own)), [first, second]);
  assert.deepEqual(await readLists(spare), await readLists(own));
  assert.equal(statSync(spare).mode & 0o777, 0o700);

  const again = releaseKeys(own, '--spare');
  assert.match(again.output, /was made before/);
  assert.equal((await readLists(own)).length, 1);

  const shown = releaseKeys(own);
  assert.match(shown.output, new RegExp(`${RegExp.escape(first.slice(0, 8))} {2}signs now`));
  assert.match(shown.output, new RegExp(`${RegExp.escape(second.slice(0, 8))} {2}spare`));
  const secrets = [own, spare].map((folder) =>
    readFileSync(join(folder, 'signing-key.pem'), 'utf8'),
  );
  for (const line of secrets.flatMap((secret) => secret.split('\n').slice(1, -2))) {
    assert.ok(!(again.output + shown.output).includes(line));
  }
});

test('a release carries the lists, and one without a spare key looks as before', async (t) => {
  const own = ownFor(t);
  await assert.rejects(releaseSigner(own), { code: 'ENOENT' });
  const { own: prepared } = await withSpare(t);
  const written = async (signer) => {
    const folder = mkdtempSync(join(tmpdir(), 'tsynapse-given-'));
    t.after(() => rmSync(folder, { recursive: true, force: true }));
    await writeManifest({ folder, version: '1.2.3', builtAt: 1766534400, programs: [], signer });
    return JSON.parse(readFileSync(join(folder, 'programs.json'), 'utf8'));
  };
  assert.deepEqual((await written(await releaseSigner(prepared))).keys, await readLists(prepared));
  assert.ok(!('keys' in (await written(await signingKey(prepared)))));
});

test('the spare key takes over when the first one is gone', async (t) => {
  const { own, spare, first } = await withSpare(t);
  rmSync(join(own, 'signing-key.pem'));
  await assert.rejects(releaseSigner(own), /is gone\. Copy signing-key\.pem of your spare key/);
  assert.ok(!existsSync(join(own, 'signing-key.pem')));

  cpSync(join(spare, 'signing-key.pem'), join(own, 'signing-key.pem'));
  const { publicKey } = await releaseSigner(own);
  assert.equal(await dropKey(own, first.slice(0, 8)), first);
  assert.deepEqual(await knownKeys(own), { signing: publicKey, keys: [publicKey] });

  renameSync(spare, `${spare}-away`);
  assert.equal((await addSpare(own, repository)).isNew, true);
  const lists = await readLists(own);
  const numbers = lists.map(({ statement }) => JSON.parse(statement).number);
  assert.equal(lists.length, 3);
  assert.ok(numbers[0] < numbers[1] && numbers[1] < numbers[2]);
});

test('a release is not signed with a key that the computers do not know', async (t) => {
  const { own } = await withSpare(t);
  rmSync(join(own, 'signing-key.pem'));
  await signingKey(own);
  await assert.rejects(releaseSigner(own), /do not know the key/);
});

test('only another key than the present one can be dropped, and it has to be clear which', async (t) => {
  const { own, first } = await withSpare(t);
  const before = await readLists(own);
  await assert.rejects(dropKey(own, first), /signs your releases/);
  for (const start of ['', '!']) await assert.rejects(dropKey(own, start), /names 0 keys/);
  assert.deepEqual(await readLists(own), before);
});

test('a damaged file stops everything', async (t) => {
  const { own } = await withSpare(t);
  const path = join(own, 'release-keys.json');
  const good = readFileSync(path, 'utf8');
  const [list] = JSON.parse(good);
  const changed = { ...list, statement: list.statement.replace('"number":', '"number":1') };
  for (const content of [
    '',
    '[]',
    '{}',
    '[{}]',
    JSON.stringify([changed]),
    JSON.stringify([list, list]),
  ]) {
    writeFileSync(path, content);
    await assert.rejects(releaseSigner(own), /is damaged/, content);
    assert.equal(releaseKeys(own, '--spare').status, 1);
  }
});

test('a computer checks the same text that is signed here', () => {
  const checked = readFileSync(join(repository, 'server/internal/release/keys.go'), 'utf8');
  const signed = readFileSync(join(repository, 'deploy/release/keys.mjs'), 'utf8');
  assert.ok(checked.includes('= "tsynapse release keys 1\\n"\n'));
  assert.ok(signed.includes("= 'tsynapse release keys 1\\n';\n"));
  assert.match(checked, /mostKeys {4}= 8\n/);
  assert.match(signed, /mostKeys = 8;/);
});
