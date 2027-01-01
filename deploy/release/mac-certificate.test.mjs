import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { copyFileSync, mkdtempSync, rmSync, statSync } from 'node:fs';
import { platform, tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { macCertificate, withMacCertificate } from './mac-certificate.mjs';

const onMac = { skip: platform() !== 'darwin' && 'only a Mac signs the app for macOS' };

function requirementOf(program) {
  const { stdout, stderr } = spawnSync('codesign', ['-d', '-r-', program], { encoding: 'utf8' });
  return (stdout + stderr).split('\n').find((line) => line.includes('designated =>'));
}

test('two versions of the app are the same app for macOS', onMac, async (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-mac-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const list = () =>
    execFileSync('security', ['list-keychains', '-d', 'user'], { encoding: 'utf8' });
  const before = list();
  const certificate = await macCertificate(folder);
  assert.equal(certificate.isNew, true);
  assert.equal(statSync(certificate.path).mode & 0o777, 0o600);
  assert.deepEqual(await macCertificate(folder), { ...certificate, isNew: false });

  const requirements = [];
  for (const source of ['/bin/ls', '/bin/cat']) {
    const program = join(folder, 'program');
    copyFileSync(source, program);
    await withMacCertificate(certificate, () => {
      const options = ['--force', '--sign', certificate.identity, '--identifier', 'example.app'];
      execFileSync('codesign', [...options, program], { stdio: 'ignore' });
    });
    requirements.push(requirementOf(program));
  }
  const own = `identifier "example.app" and certificate leaf = H"${certificate.identity.toLowerCase()}"`;
  assert.deepEqual(requirements, [`designated => ${own}`, `designated => ${own}`]);
  assert.equal(list(), before);

  const failing = withMacCertificate(certificate, () => {
    throw new Error('the signature failed');
  });
  await assert.rejects(failing, /the signature failed/);
  assert.equal(list(), before);
});
