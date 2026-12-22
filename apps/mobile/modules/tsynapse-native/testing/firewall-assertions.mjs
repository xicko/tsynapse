import assert from 'node:assert/strict';

export const address = '100.100.1.2';
export const fromTailnet = { on: 'tun0', from: '100.90.8.7', to: address, port: 5555 };
export const fromTailscaleItself = { ...fromTailnet, on: 'tailscale0' };
export const others = {
  'the Wi-Fi': { on: 'wlan0', from: '192.0.2.8', to: '192.0.2.9', port: 5555 },
  'the mobile network': { on: 'rmnet0', from: '100.70.1.1', to: '100.71.1.1', port: 5555 },
  'the Wi-Fi with a tailnet sender': { ...fromTailnet, on: 'wlan0' },
  'another VPN': { ...fromTailnet, to: '100.64.0.9' },
  'the tunnel with a sender from outside': { ...fromTailnet, from: '192.0.2.8' },
  'the interface of Tailscale with a sender from outside': {
    ...fromTailscaleItself,
    from: '192.0.2.8',
  },
  'the interface of Tailscale for another address': { ...fromTailscaleItself, to: '100.64.0.9' },
  'an app on the phone': { on: 'lo', from: '127.0.0.1', to: '127.0.0.1', port: 5555 },
};

export function assertOnlyTailnet(phone, firewall) {
  assert.equal(phone.lets(fromTailnet, { firewall }), true, 'the tailnet');
  assert.equal(phone.lets(fromTailscaleItself, { firewall }), true, 'Tailscale without its app');
  for (const [name, packet] of Object.entries(others)) {
    assert.equal(phone.lets(packet, { firewall }), false, name);
  }
  const overIPv6 = { on: 'tun0', port: 5555 };
  assert.equal(phone.lets(overIPv6, { tool: 'ip6tables', firewall }), false, 'IPv6');
}

export function assertNoLimit(phone) {
  for (const tool of ['iptables', 'ip6tables']) {
    assert.deepEqual(phone.rules({ tool, table: 'mangle', chain: 'PREROUTING' }), []);
    assert.equal(phone.has(`firewall/${tool}/mangle/tsynapse_adb`), false);
  }
  assert.deepEqual(phone.rules({ table: 'filter', chain: 'OUTPUT' }), []);
  assert.equal(phone.has('firewall/iptables/filter/tsynapse_adb_out'), false);
}

export function assertClosed(phone) {
  assert.equal(phone.isListening(), false);
  assertNoLimit(phone);
}
