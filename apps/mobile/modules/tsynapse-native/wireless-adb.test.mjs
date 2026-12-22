import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { readFileSync } from 'node:fs';
import { mkdir, readFile, rm } from 'node:fs/promises';
import { afterEach, beforeEach, describe, test } from 'node:test';

import { FakeRootedPhone } from './testing/fake-rooted-phone.mjs';
import {
  address,
  assertClosed,
  assertNoLimit,
  assertOnlyTailnet,
  fromTailnet,
  others,
} from './testing/firewall-assertions.mjs';

const app = 10_321;

let phone;

beforeEach(async () => {
  phone = await FakeRootedPhone.start();
});

afterEach(() => phone.stop());

function start(...words) {
  const run = spawn('sh', ['-s', '--', ...words], { env: phone.environment() });
  run.stdin.end(readFileSync(phone.path('module/wireless-adb.sh')));
  return { stdout: run.stdout.resume(), ended: once(run, 'close') };
}

const open = (to = address, port = 5555) => phone.ask('open', to, port);

describe('opening the port', () => {
  test('lets the tailnet in and nobody else', () => {
    assert.deepEqual(open(), ['started', 'result=done', 'port=5555', 'magisk=yes']);
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet(phone);
    assert.equal(phone.lets({ ...others['the Wi-Fi'], port: 22 }), true, 'another port');
  });

  test('is limited from its first moment', () => {
    open();
    assertOnlyTailnet(phone, 'firewall-when-opened');
  });

  test('again never takes the limit away while the port is open', () => {
    open();
    assert.equal(open('100.100.1.3')[1], 'result=done');
    assert.equal(phone.has('limit-was-removed-while-open'), false);
    assert.equal(phone.lets({ ...fromTailnet, to: '100.100.1.3' }), true);
    assert.equal(phone.lets(fromTailnet), false, 'the address of before');
    assert.equal(phone.rules({ table: 'mangle', chain: 'PREROUTING' }).length, 1);
    assert.equal(phone.rules({ table: 'filter', chain: 'OUTPUT' }).length, 1);
  });

  test('takes over a port that was open to everyone', async () => {
    await phone.openToEveryone();
    assert.equal(phone.lets(others['the Wi-Fi']), true);
    assert.equal(open()[1], 'result=done');
    assertOnlyTailnet(phone, 'firewall-when-opened');
  });

  test('stays limited when Android starts its network service again', async () => {
    open();
    await phone.restartZygote();
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet(phone);
    assert.equal(phone.letsAnswer(app), false);
  });

  test('lets nobody but ADB answer on the port', () => {
    open();
    assert.equal(phone.letsAnswer(2000), true, 'ADB');
    assert.equal(phone.letsAnswer(0), true, 'ADB as root');
    assert.equal(phone.letsAnswer(app), false, 'an app');
    assert.equal(phone.letsAnswer(app, 8080), true, 'an app on its own port');
  });

  test('an app cannot stand in for ADB when USB debugging goes off', async () => {
    open();
    await phone.turnDebuggingOff();
    phone.runTool('listen', 5555, app);
    assert.equal(phone.letsAnswer(app), false);
  });

  test('says when an app takes the port just before ADB', async () => {
    await phone.runBeforeAdbListens(`"$PHONE/bin/listen" "$1" ${app}`);
    assert.equal(open()[1], 'result=port-taken');
    assertClosed(phone);
  });

  test('says when an app has the port already', () => {
    phone.runTool('listen', 5555, app);
    assert.equal(open()[1], 'result=port-taken');
    assertClosed(phone);
  });

  for (const broken of ['iptables-mangle', 'iptables-filter', 'ip6tables-mangle']) {
    test(`stays closed when ${broken} refuses, and works again later`, async () => {
      await phone.put(`${broken}-is-broken`);
      assert.equal(open()[1], 'result=not-limited');
      assert.equal(phone.isListening(), false);
      assert.equal(phone.has('firewall-when-opened'), false, 'the port was never open');
      assert.equal(phone.calls().includes('setprop service.adb.tcp.port 5555'), false);
      assertNoLimit(phone);
      await rm(phone.path(`${broken}-is-broken`));
      open();
      assertOnlyTailnet(phone, 'firewall-when-opened');
    });
  }

  test('refuses a phone whose ADB asks nobody', async () => {
    for (const value of ['0', '']) {
      await phone.setProperties({ 'ro.adb.secure': value });
      assert.equal(open()[1], 'result=unprotected');
    }
    assert.deepEqual(phone.calls(), []);
  });

  test('changes nothing while USB debugging is off', async () => {
    await phone.setProperties({ 'init.svc.adbd': 'stopped' });
    assert.equal(open()[1], 'result=debugging-off');
    assert.deepEqual(phone.calls(), []);
  });

  test('cleans up when ADB does not listen', async () => {
    await phone.put('adb-does-not-listen');
    assert.equal(open()[1], 'result=not-listening');
    assertClosed(phone);
    assert.equal(await readFile(phone.path('props/service.adb.tcp.port'), 'utf8'), '0\n');
  });

  for (const word of ['', '192.0.2.4', '100.1.2', '100.1.1.1;reboot', '$(reboot)', '-j ACCEPT']) {
    test(`does not take ${JSON.stringify(word)} for an address`, () => {
      assert.equal(open(word)[1], 'result=no-tailnet');
      assert.deepEqual(phone.calls(), []);
    });
  }

  for (const word of ['', '0', '05555', '65536', '655350', '5555;reboot', '$(reboot)']) {
    test(`does not take ${JSON.stringify(word)} for a port`, () => {
      assert.equal(open(address, word)[1], 'result=failed');
      assert.deepEqual(phone.calls(), []);
    });
  }

  test('waits for a run that is not finished', async () => {
    await mkdir(phone.path('dev/tsynapse-wireless-adb'));
    await phone.whileWaiting('rm -rf "$PHONE/dev/tsynapse-wireless-adb" "$PHONE/while-waiting"');
    assert.equal(open()[1], 'result=done');
    assert.equal(phone.calls()[0], 'sleep 1');
    assert.equal(phone.has('dev/tsynapse-wireless-adb'), false);
  });

  test('goes on when an earlier run was killed', async () => {
    await mkdir(phone.path('dev/tsynapse-wireless-adb'));
    assert.equal(open()[1], 'result=done');
    assert.equal(phone.calls().filter((call) => call === 'sleep 1').length, 60);
  });

  test('finishes when the app is gone before the answer', async () => {
    const { stdout, ended } = start('open', address, '5555');
    stdout.destroy();
    await ended;
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet(phone);
    assert.equal(phone.has('dev/tsynapse-wireless-adb'), false);
  });
});

describe('a port that something else opened', () => {
  const wifi = { ...others['the Wi-Fi'], port: 5556 };

  beforeEach(() => phone.openToEveryone(5556));

  test('is found without a change', () => {
    assert.deepEqual(phone.ask('look'), ['started', 'result=done', 'port=5556', 'magisk=yes']);
    assert.deepEqual(phone.calls().slice(2), []);
    assert.equal(phone.lets(wifi), true);
  });

  test('is ADB, and root can tell', () => {
    phone.runTool('listen', 8080, app);
    assert.equal(phone.ask('verify', 5556)[1], 'result=done');
    assert.equal(phone.ask('verify', 8080)[1], 'result=port-taken');
    assert.deepEqual(phone.ask('verify', 5555).slice(1, 3), ['result=not-listening', 'port=5556']);
    assert.equal(phone.ask('verify', '5556;reboot')[1], 'result=failed');
    assert.deepEqual(phone.calls().slice(2), []);
  });

  test('is not moved to another number', () => {
    assert.deepEqual(open().slice(0, 3), ['started', 'result=other-port', 'port=5556']);
    assert.equal(phone.isListening(5556), true);
    assert.deepEqual(phone.calls().slice(2), []);
  });

  test('can be limited where it is', () => {
    assert.equal(open(address, 5556)[1], 'result=done');
    assert.equal(phone.isListening(5556), true);
    assert.equal(phone.lets(wifi), false);
    assert.equal(phone.lets({ ...fromTailnet, port: 5556 }), true);
    assert.equal(phone.lets({ ...wifi, port: 5555 }), true, 'a port that is not the one of ADB');
  });

  test('can be closed', () => {
    assert.deepEqual(phone.ask('close').slice(0, 3), ['started', 'result=done', 'port=5556']);
    assert.deepEqual(phone.listeners(), []);
  });

  test('is found when Android keeps it in its settings', async () => {
    await phone.turnOff();
    await phone.setProperties({ 'persist.adb.tcp.port': '5557' });
    assert.ok(phone.ask('look').includes('port=5557'));
  });
});

test('looking at a phone on which nothing is open finds no port', () => {
  assert.deepEqual(phone.ask('look'), ['started', 'result=done', 'magisk=yes']);
  assert.deepEqual(phone.calls(), []);
});

describe('closing the port', () => {
  test('stops ADB from listening before the limit goes', () => {
    open();
    assert.deepEqual(phone.ask('close'), ['started', 'result=done', 'port=5555', 'magisk=yes']);
    assertClosed(phone);
    assert.equal(phone.has('limit-was-removed-while-open'), false);
  });

  test('that something else opened for everyone', async () => {
    await phone.openToEveryone();
    assert.equal(phone.ask('close')[1], 'result=done');
    assertClosed(phone);
  });

  test('that another program opens at every start', async () => {
    await phone.setProperties({ 'persist.adb.tcp.port': '5555' });
    open();
    assert.equal(phone.ask('close')[1], 'result=done');
    assertClosed(phone);
  });

  test('keeps the limit when ADB goes on listening', async () => {
    open();
    await phone.put('adbd-is-stuck');
    assert.equal(phone.ask('close')[1], 'result=still-open');
    assertOnlyTailnet(phone);
    const setting = await readFile(phone.path('props/service.adb.tcp.port'), 'utf8');
    assert.equal(setting, '5555\n', 'the setting names the port that is still open');
  });

  test('does not start ADB while USB debugging is off', async () => {
    open();
    await phone.turnDebuggingOff();
    const before = phone.calls().length;
    assert.equal(phone.ask('close')[1], 'result=done');
    assert.equal(phone.calls().slice(before).includes('setprop ctl.restart adbd'), false);
    assertClosed(phone);
  });

  test('that is closed does not start ADB', () => {
    assert.equal(phone.ask('close')[1], 'result=done');
    assert.equal(phone.calls().includes('setprop ctl.restart adbd'), false);
  });
});

test('runs that start together take turns', async () => {
  await phone.whileWaiting('/bin/sleep 0.05');
  const words = [1, 2, 3].flatMap(() => [['open', address, '5555'], ['close']]);
  await Promise.all(words.map((each) => start(...each).ended));
  assert.equal(phone.has('limit-was-removed-while-open'), false);
  if (phone.isListening()) assertOnlyTailnet(phone);
  else assertClosed(phone);
});
