import type { Node, NodeDisk } from '@tsynapse/api';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const gigabyte = 1_000_000_000;
const hour = 3_600_000;

const disk = (free: number, more: Partial<NodeDisk> = {}): NodeDisk => ({
  freeBytes: free * gigabyte,
  totalBytes: 932 * gigabyte,
  ...more,
});

async function openComputer(part: Partial<Node>) {
  const computer = createDevice({ id: 'desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [computer] });
  hub.answer('get', '/devices/{deviceId}', computer);
  hub.answer('get', '/nodes', {
    items: [
      {
        id: 'desk',
        name: 'desk.example.test',
        displayName: 'Desk',
        version: '1',
        os: 'linux',
        arch: 'amd64',
        capabilities: [],
        withheldCapabilities: [],
        connected: true,
        connectedAt: '2026-01-02T03:04:05Z',
        ...part,
      },
    ],
  });
  await openApp(hub, '/devices/desk');
  await screen.findByText('Last seen');
}

const ago = (hours: number) => new Date(Date.now() - hours * hour).toISOString();

test('Linux in WSL shows its own room and that of the drive below it', async () => {
  await openComputer({
    disks: [disk(613), disk(54, { name: 'C:', holdsLinux: true, fullInSeconds: 9 * 3_600 })],
    disksAt: ago(1),
  });
  expect(await screen.findByText('613 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('This Linux')).toBeOnTheScreen();
  expect(screen.getByText('C: of Windows')).toBeOnTheScreen();
  expect(screen.getByText('54 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('In about 9 hours')).toBeOnTheScreen();
  expect(screen.getByText(/^The disk file of this Linux is on C:/)).toBeOnTheScreen();
  expect(screen.queryByText('Measured')).toBeNull();
});

test('a computer that is off says how old the number is', async () => {
  await openComputer({ disks: [disk(240)], disksAt: ago(50), connected: false });
  expect(await screen.findByText('240 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('Free')).toBeOnTheScreen();
  expect(screen.getByText('2 days ago')).toBeOnTheScreen();
  expect(screen.queryByText('Full at this pace')).toBeNull();
});

test('a computer that says nothing about its disks has no such part', async () => {
  await openComputer({});
  expect(screen.queryByText('Free room')).toBeNull();
});
