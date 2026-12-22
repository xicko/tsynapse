import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdir, readFile, rm } from 'node:fs/promises';
import { afterEach, beforeEach, describe, test } from 'node:test';

import { FakeRootedPhone } from './testing/fake-rooted-phone.mjs';
import { address, assertOnlyTailnet, fromTailnet, others } from './testing/firewall-assertions.mjs';

const kept = 'data/adb/tsynapse-wireless-adb/address';
const installed = 'data/adb/modules/tsynapse-wireless-adb';

let phone;

beforeEach(async () => {
  phone = await FakeRootedPhone.start();
});

afterEach(() => phone.stop());

function keptBy(answer) {
  return answer.find((line) => line.startsWith('kept='))?.slice('kept='.length);
}

describe('after a restart', () => {
  const zip = 'the module';
  const sha256 = createHash('sha256').update(zip).digest('hex');

  beforeEach(async () => {
    await phone.put('module.zip', zip);
    await phone.put('wish');
  });

  const open = (to = address, port = 5555) => phone.ask('open', to, port);
  const keep = ({ hash = sha256, port = 5555 } = {}) =>
    phone.ask('keep', address, port, phone.path('module.zip'), hash, phone.path('wish'));

  async function restart() {
    await phone.turnOff();
    phone.runModuleScript('service.sh');
  }

  test('the port is closed unless the owner asked for more', async () => {
    open();
    await restart();
    assert.deepEqual(phone.calls(), []);
  });

  test('installs a copy that only root can change', async () => {
    assert.deepEqual(keep(), ['started', 'result=done', 'magisk=yes', `kept=${sha256}`]);
    assert.equal(await readFile(phone.path('installed.zip'), 'utf8'), zip);
    const copy = 'data/adb/tsynapse-wireless-adb/module.zip';
    assert.deepEqual(phone.calls(), [`magisk --install-module ${phone.path(copy)}`]);
    assert.equal(phone.has(copy), false);
  });

  test('installs nothing that is not the module of the app', async () => {
    assert.equal(keep({ hash: '0'.repeat(64) })[1], 'result=wrong-module');
    assert.equal(keep({ hash: '' })[1], 'result=wrong-module');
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
      test ! -s "$PHONE/firewall/iptables/mangle/PREROUTING" || touch "$PHONE/was-too-early"
      if [ "$(cat "$PHONE/props/sys.boot_completed")" = 1 ]; then echo running >"$PHONE/props/init.svc.adbd"; fi
      echo 1 >"$PHONE/props/sys.boot_completed"
    `);
    phone.runModuleScript('service.sh');
    assert.equal(phone.isListening(), true);
    assert.equal(phone.has('was-too-early'), false);
    assertOnlyTailnet(phone, 'firewall-when-opened');
  });

  test('opens nothing and goes away once the app or its data is gone', async () => {
    keep();
    await rm(phone.path('wish'));
    assert.equal(keptBy(phone.ask('look')), undefined);
    await restart();
    assert.deepEqual(phone.calls(), []);
    assert.equal(phone.has(`${installed}/remove`), true);
    await phone.put('wish');
    await restart();
    assert.equal(phone.isListening(), false);
  });

  test('opens the port that the owner said yes to', async () => {
    assert.ok(keep({ port: 5557 }).includes(`kept=${sha256}`));
    await restart();
    assert.equal(phone.isListening(5557), true);
    assert.equal(phone.lets({ ...others['the Wi-Fi'], port: 5557 }), false);
  });

  test('takes only a port and an address', () => {
    assert.equal(keep({ port: '5557;reboot' })[1], 'result=failed');
    assert.equal(phone.ask('keep', '192.0.2.4', 5555, '', '', '')[1], 'result=no-tailnet');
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
      const answer = phone.ask(word);
      assert.equal(answer[1], 'result=done');
      assert.equal(keptBy(answer), undefined);
      assert.equal(phone.has(`${installed}/remove`), true);
      assert.equal(phone.has('data/adb/modules_update/tsynapse-wireless-adb'), false);
      await restart();
      assert.deepEqual(phone.calls(), []);
    });
  }

  test('"forget" leaves an open port open', () => {
    open();
    keep();
    phone.ask('forget');
    assert.equal(phone.isListening(), true);
    assertOnlyTailnet(phone);
  });

  test('can be asked for again after it was turned off', () => {
    keep();
    phone.ask('forget');
    assert.equal(keptBy(keep()), sha256);
  });

  test('uses the address that the phone had last', async () => {
    keep();
    open('100.100.1.3');
    await restart();
    assert.equal(phone.lets({ ...fromTailnet, to: '100.100.1.3' }), true);
    assert.equal(phone.lets(fromTailnet), false);
  });

  for (const mark of ['remove', 'disable']) {
    test(`reports a module that was turned off with "${mark}" in Magisk`, async () => {
      keep();
      await phone.put(`${installed}/${mark}`);
      assert.equal(keptBy(phone.ask('look')), undefined);
    });
  }

  test('leaves nothing behind when Magisk removes the module', () => {
    keep();
    phone.runModuleScript('uninstall.sh');
    assert.equal(phone.has('data/adb/tsynapse-wireless-adb'), false);
  });

  test('tells the app which version is installed', () => {
    keep();
    assert.equal(keptBy(phone.ask('look')), sha256);
    assert.equal(keptBy(open()), sha256);
  });

  describe('with another module that opens ADB at every start', () => {
    const script = 'setprop service.adb.tcp.port 5555\nsetprop ctl.restart adbd\n';

    beforeEach(() => phone.installModule('some-adb', script));

    test('names it, whatever it is called', async () => {
      assert.ok(phone.ask('look').includes('other-module=yes'));
      await phone.put('data/adb/modules/some-adb/disable');
      assert.equal(phone.ask('look').includes('other-module=yes'), false);
    });

    test('installs no second one and leaves the first as it is', async () => {
      assert.equal(keep()[1], 'result=other-module');
      assert.equal(phone.has(installed), false);
      assert.equal(phone.has(kept), false);
      assert.deepEqual(phone.calls(), []);
      const file = phone.path('data/adb/modules/some-adb/service.sh');
      assert.equal(await readFile(file, 'utf8'), script);
    });

    test('still limits the port when the owner asks for it', () => {
      assert.ok(open().includes('other-module=yes'));
      assertOnlyTailnet(phone);
    });
  });

  test('finds a start script without a module', async () => {
    await mkdir(phone.path('data/adb/service.d'));
    await phone.put('data/adb/service.d/adb.sh', 'resetprop service.adb.tcp.port 5555\n');
    assert.equal(keep()[1], 'result=other-module');
  });

  test('a module that has nothing to do with ADB is no reason to stop', async () => {
    await phone.installModule('fonts', 'echo fonts\n');
    assert.equal(keep()[1], 'result=done');
  });
});
