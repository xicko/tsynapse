import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { prepareAppImage, toolsOf } from './appimage.mjs';

const digestOf = (content) => createHash('sha256').update(content).digest('hex');

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-appimage-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

const tools = {
  deploy: {
    file: join('deploy', 'deploy.AppImage'),
    address: 'https://a.test/deploy',
    sha256: digestOf('good deploy'),
  },
  runtime: { file: 'runtime', address: 'https://a.test/runtime', sha256: digestOf('good runtime') },
};

test('a tool that another build left there unchecked is replaced, and a good one stays', async (t) => {
  const folder = folderFor(t);
  const asked = [];
  const get = (address) => {
    asked.push(address);
    return Promise.resolve(Buffer.from(`good ${address.split('/').at(-1)}`));
  };
  writeFileSync(join(folder, 'runtime'), 'the newest of today');
  const environment = await prepareAppImage({ tools, folder, get });
  assert.equal(readFileSync(environment.LDAI_RUNTIME_FILE, 'utf8'), 'good runtime');
  const deploy = join(folder, tools.deploy.file);
  assert.equal(readFileSync(deploy, 'utf8'), 'good deploy');
  assert.equal(statSync(deploy).mode & 0o777, 0o755);
  await prepareAppImage({ tools, folder, get });
  assert.deepEqual(asked, [tools.deploy.address, tools.runtime.address]);
});

test('a changed download ends the release and is not kept', async (t) => {
  const folder = folderFor(t);
  const get = () => Promise.resolve(Buffer.from('something else'));
  await assert.rejects(prepareAppImage({ tools, folder, get }), /is not the program/);
  assert.throws(() => statSync(join(folder, tools.deploy.file)), /ENOENT/);
});

test('each tool has one fixed version and its checksum for both processors', () => {
  for (const processor of ['x86_64', 'aarch64']) {
    for (const { address, sha256 } of Object.values(toolsOf(processor))) {
      assert.match(sha256, /^[0-9a-f]{64}$/);
      assert.match(address, /^https:\/\/github\.com\//);
      assert.doesNotMatch(address, /\/(continuous|latest)\//);
    }
  }
});
