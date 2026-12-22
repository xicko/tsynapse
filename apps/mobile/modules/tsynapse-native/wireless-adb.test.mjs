import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { once } from 'node:events';
import { readFileSync } from 'node:fs';
import { mkdir, readFile, rm } from 'node:fs/promises';
import { afterEach, beforeEach, describe, test } from 'node:test';

import { FakeRootedPhone } from './testing/fake-rooted-phone.mjs';

const address = '100.100.1.2';
const fromTailnet = { on: 'tun0', from: '100.90.8.7', to: address, port: 5555 };
const others = {
  'the Wi-Fi': { on: 'wlan0', from: '192.0.2.8', to: '192.0.2.9', port: 5555 },
  'the mobile network': { on: 'rmnet0', from: '100.70.1.1', to: '100.71.1.1', port: 5555 },
  'the Wi-Fi with a tailnet sender': { ...fromTailnet, on: 'wlan0' },
  'another VPN': { ...fromTailnet, to: '100.64.0.9' },
  'the tunnel with a sender from outside': { ...fromTailnet, from: '192.0.2.8' },
  'an app on the phone': { on: 'lo', from: '127.0.0.1', to: '127.0.0.1', port: 5555 },
};
const kept = 'data/adb/tsynapse-wireless-adb/address';
const installed = 'data/adb/modules/tsynapse-wireless-adb';

let phone;

beforeEach(async () => {
  phone = await FakeRootedPhone.start();
});

afterEach(() => phone.stop());

function assertOnlyTailnet(firewall) {
  assert.equal(phone.lets(fromTailnet, { firewall }), true, 'the tailnet');
  for (const [name, packet] of Object.entries(others)) {
    assert.equal(phone.lets(packet, { firewall }), false, name);
  }
  const overIPv6 = { on: 'tun0', port: 5555 };
  assert.equal(phone.lets(overIPv6, { tables: 'ip6tables', firewall }), false, 'IPv6');
}

function assertClosed() {
  assert.equal(phone.isListening(), false);
  for (const tables of ['iptables', 'ip6tables']) {
    assert.deepEqual(phone.rules(tables).read('INPUT'), []);
    assert.equal(phone.has(`firewall/${tables}/tsynapse_adb`), false);
  }
}

function start(...words) {
  const run = spawn('sh', ['-s', '--', ...words], { env: phone.environment() });
  run.stdin.end(readFileSync(phone.path('module/wireless-adb.sh')));
  return { stdout: run.stdout.resume(), ended: once(run, 'close') };
}

describe('opening the port', () => {
  test('lets the tailnet in and nobody else', () => {
    assert.deepEqual(phone.ask('open', address), ['started', 'result=done', 'magisk=yes']);
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet();
    assert.equal(phone.lets({ ...others['the Wi-Fi'], port: 22 }), true, 'another port');
  });

  test('is limited from its first moment', () => {
    phone.ask('open', address);
    assertOnlyTailnet('firewall-when-opened');
  });

  test('again never takes the limit away while the port is open', () => {
    phone.ask('open', address);
    assert.equal(phone.ask('open', '100.100.1.3')[1], 'result=done');
    assert.equal(phone.has('limit-was-removed-while-open'), false);
    assert.equal(phone.lets({ ...fromTailnet, to: '100.100.1.3' }), true);
    assert.equal(phone.lets(fromTailnet), false, 'the address of before');
    assert.equal(phone.rules('iptables').read('INPUT').length, 1);
  });

  test('takes over a port that was open to everyone', async () => {
    await phone.openToEveryone();
    assert.equal(phone.lets(others['the Wi-Fi']), true);
    assert.equal(phone.ask('open', address)[1], 'result=done');
    assertOnlyTailnet('firewall-when-opened');
  });

  for (const tables of ['iptables', 'ip6tables']) {
    test(`stays closed when ${tables} refuses, and works again later`, async () => {
      await phone.put(`${tables}-is-broken`);
      assert.equal(phone.ask('open', address)[1], 'result=not-limited');
      assert.equal(phone.isListening(), false);
      assert.equal(phone.has('firewall-when-opened'), false, 'the port was never open');
      assert.equal(phone.calls().includes('setprop service.adb.tcp.port 5555'), false);
      assert.deepEqual(phone.rules('iptables').read('INPUT'), [], 'no half of a limit is left');
      await rm(phone.path(`${tables}-is-broken`));
      phone.ask('open', address);
      assertOnlyTailnet('firewall-when-opened');
    });
  }

  test('refuses a phone whose ADB asks nobody', async () => {
    for (const value of ['0', '']) {
      await phone.setProperties({ 'ro.adb.secure': value });
      assert.equal(phone.ask('open', address)[1], 'result=unprotected');
    }
    assert.deepEqual(phone.calls(), []);
  });

  test('changes nothing while USB debugging is off', async () => {
    await phone.setProperties({ 'init.svc.adbd': 'stopped' });
    assert.equal(phone.ask('open', address)[1], 'result=debugging-off');
    assert.deepEqual(phone.calls(), []);
  });

  test('cleans up when ADB does not listen', async () => {
    await phone.put('port-is-taken');
    assert.equal(phone.ask('open', address)[1], 'result=not-listening');
    assertClosed();
    assert.equal(await readFile(phone.path('props/service.adb.tcp.port'), 'utf8'), '0\n');
  });

  for (const word of ['', '192.0.2.4', '100.1.2', '100.1.1.1;reboot', '$(reboot)', '-j ACCEPT']) {
    test(`does not take ${JSON.stringify(word)} for an address`, () => {
      assert.equal(phone.ask('open', word)[1], 'result=no-tailnet');
      assert.deepEqual(phone.calls(), []);
    });
  }

  test('waits for a run that is not finished', async () => {
    await mkdir(phone.path('dev/tsynapse-wireless-adb'));
    await phone.whileWaiting('rm -rf "$PHONE/dev/tsynapse-wireless-adb" "$PHONE/while-waiting"');
    assert.equal(phone.ask('open', address)[1], 'result=done');
    assert.equal(phone.calls()[0], 'sleep 1');
    assert.equal(phone.has('dev/tsynapse-wireless-adb'), false);
  });

  test('goes on when an earlier run was killed', async () => {
    await mkdir(phone.path('dev/tsynapse-wireless-adb'));
    assert.equal(phone.ask('open', address)[1], 'result=done');
    assert.equal(phone.calls().filter((call) => call === 'sleep 1').length, 60);
  });

  test('finishes when the app is gone before the answer', async () => {
    const { stdout, ended } = start('open', address);
    stdout.destroy();
    await ended;
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet();
    assert.equal(phone.has('dev/tsynapse-wireless-adb'), false);
  });
});

describe('closing the port', () => {
  test('stops ADB from listening before the limit goes', () => {
    phone.ask('open', address);
    assert.deepEqual(phone.ask('close'), ['started', 'result=done', 'magisk=yes']);
    assertClosed();
    assert.equal(phone.has('limit-was-removed-while-open'), false);
  });

  test('that something else opened for everyone', async () => {
    await phone.openToEveryone();
    assert.equal(phone.ask('close')[1], 'result=done');
    assertClosed();
  });

  test('that another program opens at every start', async () => {
    await phone.setProperties({ 'persist.adb.tcp.port': '5555' });
    phone.ask('open', address);
    assert.equal(phone.ask('close')[1], 'result=done');
    assertClosed();
  });

  test('keeps the limit when ADB goes on listening', async () => {
    phone.ask('open', address);
    await phone.put('adbd-is-stuck');
    assert.equal(phone.ask('close')[1], 'result=still-open');
    assertOnlyTailnet();
  });

  test('that is closed does not start ADB', () => {
    assert.equal(phone.ask('close')[1], 'result=done');
    assert.equal(phone.calls().includes('setprop ctl.restart adbd'), false);
  });
});

test('runs that start together take turns', async () => {
  await phone.whileWaiting('/bin/sleep 0.05');
  const words = [['open', address], ['close'], ['open', address], ['close'], ['open', address]];
  await Promise.all(words.map((each) => start(...each).ended));
  assert.equal(phone.has('limit-was-removed-while-open'), false);
  if (phone.isListening()) assertOnlyTailnet();
  else assertClosed();
});

describe('after a restart', () => {
  const zip = 'the module';
  const sha256 = createHash('sha256').update(zip).digest('hex');

  beforeEach(() => phone.put('module.zip', zip));

  const keep = (hash = sha256) => phone.ask('keep', address, phone.path('module.zip'), hash);

  test('the port is closed unless the owner asked for more', async () => {
    phone.ask('open', address);
    await phone.turnOff();
    phone.runModuleScript('service.sh');
    assert.deepEqual(phone.calls(), []);
  });

  test('installs a copy that only root can change', async () => {
    assert.deepEqual(keep(), ['started', 'result=done', 'magisk=yes', 'kept=yes']);
    assert.equal(await readFile(phone.path('installed.zip'), 'utf8'), zip);
    const copy = 'data/adb/tsynapse-wireless-adb/module.zip';
    assert.deepEqual(phone.calls(), [`magisk --install-module ${phone.path(copy)}`]);
    assert.equal(phone.has(copy), false);
  });

  test('installs nothing that is not the module of the app', async () => {
    assert.equal(keep('0'.repeat(64))[1], 'result=wrong-module');
    assert.equal(keep('')[1], 'result=wrong-module');
    await rm(phone.path('module.zip'));
    assert.equal(keep()[1], 'result=wrong-module');
    assert.deepEqual(phone.calls(), []);
    assert.equal(phone.has(kept), false);
  });

  test('says when Magisk does not install it', async () => {
    await phone.put('magisk-is-broken');
    assert.deepEqual(keep(), ['started', 'result=not-installed', 'magisk=yes']);
    assert.equal(phone.has(kept), false);
  });

  test('says when there is no Magisk', async () => {
    await rm(phone.path('bin/magisk'));
    assert.deepEqual(keep(), ['started', 'result=no-magisk']);
  });

  test('opens the port for the tailnet once the phone has started', async () => {
    keep();
    await phone.turnOff();
    await phone.setProperties({ 'sys.boot_completed': '', 'init.svc.adbd': '' });
    await phone.whileWaiting(`
      test ! -s "$PHONE/firewall/iptables/INPUT" || touch "$PHONE/was-too-early"
      if [ "$(cat "$PHONE/props/sys.boot_completed")" = 1 ]; then echo running >"$PHONE/props/init.svc.adbd"; fi
      echo 1 >"$PHONE/props/sys.boot_completed"
    `);
    phone.runModuleScript('service.sh');
    assert.equal(phone.isListening(), true);
    assert.equal(phone.has('was-too-early'), false);
    assertOnlyTailnet('firewall-when-opened');
  });

  test('opens nothing once the app is gone', async () => {
    keep();
    await phone.turnOff();
    await rm(phone.path('apps/com.xicko.tsynapse'));
    phone.runModuleScript('service.sh');
    assert.deepEqual(phone.calls(), []);
  });

  test('opens nothing when the owner turned it off while the phone started', async () => {
    keep();
    await phone.turnOff();
    await phone.setProperties({ 'sys.boot_completed': '' });
    await phone.whileWaiting(`
      echo 1 >"$PHONE/props/sys.boot_completed"
      rm "$PHONE/${kept}"
    `);
    phone.runModuleScript('service.sh');
    assert.equal(phone.isListening(), false);
  });

  for (const word of ['close', 'forget']) {
    test(`stays closed after "${word}"`, async () => {
      keep();
      assert.deepEqual(phone.ask(word), ['started', 'result=done', 'magisk=yes']);
      assert.equal(phone.has(`${installed}/remove`), true);
      assert.equal(phone.has('data/adb/modules_update/tsynapse-wireless-adb'), false);
      await phone.turnOff();
      phone.runModuleScript('service.sh');
      assert.deepEqual(phone.calls(), []);
    });
  }

  test('"forget" leaves an open port open', () => {
    phone.ask('open', address);
    keep();
    phone.ask('forget');
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet();
  });

  test('can be asked for again after it was turned off', () => {
    keep();
    phone.ask('forget');
    assert.ok(keep().includes('kept=yes'));
  });

  test('uses the address that the phone had last', async () => {
    keep();
    phone.ask('open', '100.100.1.3');
    await phone.turnOff();
    phone.runModuleScript('service.sh');
    assert.equal(phone.lets({ ...fromTailnet, to: '100.100.1.3' }), true);
    assert.equal(phone.lets(fromTailnet), false);
  });

  for (const mark of ['remove', 'disable']) {
    test(`reports a module that was turned off with "${mark}" in Magisk`, async () => {
      keep();
      await phone.put(`${installed}/${mark}`);
      assert.equal(phone.ask('open', address).includes('kept=yes'), false);
    });
  }

  test('leaves nothing behind when Magisk removes the module', () => {
    keep();
    phone.runModuleScript('uninstall.sh');
    assert.equal(phone.has('data/adb/tsynapse-wireless-adb'), false);
  });

  test('names another module that opens the port', async () => {
    await mkdir(phone.path('data/adb/modules/wireless-adb'));
    await phone.put('data/adb/modules/wireless-adb/module.prop');
    assert.ok(phone.ask('open', address).includes('other-module=yes'));
    await phone.put('data/adb/modules/wireless-adb/disable');
    assert.equal(phone.ask('open', address).includes('other-module=yes'), false);
  });
});

test('the module asks for the app by its package name', async () => {
  const { expo } = JSON.parse(await readFile(new URL('../../app.json', import.meta.url), 'utf8'));
  const script = await readFile(phone.path('module/wireless-adb.sh'), 'utf8');
  assert.match(script, new RegExp(`^app=${expo.android.package}$`, 'm'));
});
