import assert from 'node:assert/strict';
import { existsSync, readdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { Computer, computerWith, login, refused, succeeded } from './testing/computer.mjs';

async function installed(computer, version, made) {
  const folder = await computer.release(version, made);
  return computer.run(join(folder, 'hub.sh'), ['install', login]);
}

async function added(computer, version, made) {
  const folder = await computer.macApp(version, made);
  return computer.run(join(folder, 'hub.sh'), ['install']);
}

test('a hub keeps the app for Macs of the release before', async (t) => {
  const computer = new Computer(t);
  succeeded(await installed(computer, 'v1', { macApp: 'mac v1' }));
  assert.equal(computer.offeredToMacs(), undefined);
  const output = succeeded(await installed(computer, 'v2'));
  assert.match(output, /keeps offering the one of v1/);
  assert.equal(computer.offeredToMacs(), 'mac v1');
  assert.match(computer.read(join('macos', 'programs.json')), /"version": "v1"/);
  assert.deepEqual([computer.mode('macos'), computer.mode('macos/programs.json')], ['755', '644']);
  assert.equal(existsSync(join(computer.home, 'macos.old')), false);

  succeeded(await installed(computer, 'v3'));
  assert.equal(computer.offeredToMacs(), 'mac v1');
  succeeded(await installed(computer, 'v4', { macApp: 'mac v4' }));
  succeeded(await installed(computer, 'v5'));
  assert.equal(computer.offeredToMacs(), 'mac v4');
});

test('a Mac adds its app later, while the hub runs on', async (t) => {
  const computer = await computerWith(t, 'v1');
  const before = computer.calls().length;
  assert.match(succeeded(await added(computer, 'v1')), /offers the app for Macs of v1/);
  assert.equal(computer.offeredToMacs(), 'v1');
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.calls().slice(before), []);
  succeeded(await added(computer, 'v2'));
  assert.equal(computer.offeredToMacs(), 'v2');
  assert.deepEqual(readdirSync(join(computer.home, 'macos')).length, 2);
});

test('an app for Macs that the hub could not use is refused', async (t) => {
  const nobody = new Computer(t);
  refused(await added(nobody, 'v1'), /there is no hub/);

  const computer = await computerWith(t, 'v1');
  refused(await added(computer, 'v1', { signer: 'other' }), /signed with another key/);
  const damaged = await computer.macApp('v2');
  writeFileSync(join(damaged, 'VERSION'), 'changed');
  refused(computer.run(join(damaged, 'hub.sh'), ['install']), /damaged/);
  assert.equal(computer.offeredToMacs(), undefined);

  succeeded(await installed(computer, 'v2', { macApp: 'mac v2' }));
  refused(await added(computer, 'v2'), /has an app for Macs of its own/);
});

test('an app for Macs with another key is not kept, and the update goes on', async (t) => {
  const computer = new Computer(t);
  succeeded(await installed(computer, 'v1', { macApp: 'mac v1' }));
  const output = succeeded(await installed(computer, 'v2', { signer: 'new' }));
  assert.match(output, /signed with another key/);
  assert.equal(computer.offeredToMacs(), undefined);
  assert.equal(computer.docker.running, 'v2');
});

test('an update does not need the image of the version before', async (t) => {
  const computer = new Computer(t);
  succeeded(await installed(computer, 'v1', { macApp: 'mac v1' }));
  computer.change({ unreadable: true });
  const output = succeeded(await installed(computer, 'v2'));
  assert.match(output, /could not be kept/);
  assert.equal(computer.docker.running, 'v2');
});

test('a power cut while the app is looked for keeps no old version forever', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ opened: { 'tsynapse-opened': 'v1' } });
  succeeded(await installed(computer, 'v2'));
  succeeded(await installed(computer, 'v3', { macApp: 'mac v3' }));
  assert.deepEqual(computer.docker.opened, {});
  assert.deepEqual(computer.docker.images, ['v2', 'v3']);
});
