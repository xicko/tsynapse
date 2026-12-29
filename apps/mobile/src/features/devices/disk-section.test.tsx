import type { Node, NodeDisk } from '@tsynapse/api';
import { fireEvent, screen } from 'expo-router/testing-library';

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
  await screen.findByRole('button', { name: 'Copy IP' });
}

const ago = (hours: number) => new Date(Date.now() - hours * hour).toISOString();

test('Linux in WSL shows its own room and that of the drive below it', async () => {
  await openComputer({
    disks: [disk(613), disk(54, { name: 'C:', holdsLinux: true, fullInSeconds: 16 * 3_600 })],
    disksAt: ago(1),
  });
  expect(await screen.findByText('613 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('This Linux')).toBeOnTheScreen();
  expect(screen.getByText('C: of Windows')).toBeOnTheScreen();
  expect(screen.getByText('54 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('In about 15 hours')).toBeOnTheScreen();
  expect(screen.getByText(/^The disk file of this Linux is on C:/)).toBeOnTheScreen();
  expect(screen.queryByText('Measured')).toBeNull();
});

test('a computer that is off says how old the number is', async () => {
  await openComputer({ disks: [disk(240)], disksAt: ago(50), connected: false });
  expect(await screen.findByText('240 GB of 932 GB')).toBeOnTheScreen();
  expect(screen.getByText('Free')).toBeOnTheScreen();
  expect(screen.getByText('2 days ago')).toBeOnTheScreen();
  expect(screen.queryByText('Full at this speed')).toBeNull();
});

test('a computer that says nothing about its disks has no such part', async () => {
  await openComputer({});
  expect(screen.queryByText('Free space')).toBeNull();
});

test('each disk shows how its room went', async () => {
  const room = (freeBytes: number) => ({
    items: [{ at: '2026-12-26T12:00:00Z', freeBytes: freeBytes * gigabyte }],
  });
  hub.answer('get', '/nodes/{nodeId}/disk-history', {
    from: '2026-12-19T12:00:00Z',
    until: '2026-12-26T12:00:00Z',
    disks: [room(613), { name: 'C:', ...room(54) }],
  });
  await openComputer({
    disks: [disk(613), disk(54, { name: 'C:', holdsLinux: true })],
    disksAt: ago(1),
  });
  fireEvent.press(await screen.findByRole('button', { name: 'C: of Windows, 54 GB of 932 GB' }));
  const plot = await screen.findByRole('slider', { name: 'C: of Windows in the last 7 days' });
  expect(plot.props['aria-valuetext']).toMatch(/Free 54 GB$/);
});

test('a disk with little room names the folder that grew', async () => {
  let asked = 0;
  hub.answer('get', '/devices/{deviceId}/grown-folder', () => {
    asked += 1;
    return { folder: '~/reports', bytes: 72 * gigabyte, since: ago(7 * 24) };
  });
  const part: Partial<Node> = {
    capabilities: ['terminal'],
    disks: [disk(11, { hasGrown: true })],
    disksAt: ago(1),
  };
  await openComputer(part);
  expect(await screen.findByText('~/reports')).toBeOnTheScreen();
  expect(screen.getByText('72 GB of it came in the last 7 days.')).toBeOnTheScreen();
  expect(asked).toBe(1);
});

test('a disk where nothing stands out asks for no folder', async () => {
  const ask = jest.fn(() => ({}));
  hub.answer('get', '/devices/{deviceId}/grown-folder', ask);
  await openComputer({ capabilities: ['terminal'], disks: [disk(11)], disksAt: ago(1) });
  expect(await screen.findByText('11 GB of 932 GB')).toBeOnTheScreen();
  expect(ask).not.toHaveBeenCalled();
});
