import { createDevice } from '@/testing/device-fixture';

import { remoteDesktopOf } from './remote-desktop';

const addresses = ['100.64.0.2', 'fd7a:115c:a1e0::2'];
const usual = 'http://100.64.0.1:7420';
const besideAVpn = 'http://[fd7a:115c:a1e0::1]:7420';

test.each([
  ['windows', usual, 'rdp://full%20address=s:100.64.0.2:3389'],
  ['windows', besideAVpn, 'rdp://full%20address=s:%5Bfd7a:115c:a1e0::2%5D:3389'],
  ['macOS', usual, 'vnc://100.64.0.2'],
  ['macOS', 'https://hub.example.ts.net', 'vnc://100.64.0.2'],
  ['macOS', besideAVpn, 'vnc://[fd7a:115c:a1e0::2]'],
])('the link to %s follows the way to the hub at %s', (os, hubAddress, url) => {
  expect(remoteDesktopOf(createDevice({ os, addresses }), hubAddress)?.url).toBe(url);
});

test('a computer with one address is opened at that one', () => {
  const only = (address: string) => createDevice({ os: 'macOS', addresses: [address] });
  expect(remoteDesktopOf(only('fd7a:115c:a1e0::2'), usual)?.url).toBe('vnc://[fd7a:115c:a1e0::2]');
  expect(remoteDesktopOf(only('100.64.0.2'), besideAVpn)?.url).toBe('vnc://100.64.0.2');
});
