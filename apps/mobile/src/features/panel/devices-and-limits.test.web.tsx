import type { AgentAccount } from '@tsynapse/api';
import { waitFor } from '@testing-library/react-native';

import type * as FakeShell from '@/testing/fake-shell';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice, wiredCard } from '@/testing/device-fixture';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';
import { findNamed, pageText, pressNamed } from '@/testing/find-in-browser';

import { Panel } from './panel';

jest.mock('@/testing/open-app', () => ({ openApp: jest.fn() }));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();
const { hub } = installFakeAgents();

const minutesAgo = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const asked = (path: string) => hub.requests.filter((request) => request.path === path).length;

const accountRead = (minutes: number): AgentAccount => ({
  id: 'a',
  provider: 'claude',
  plan: 'Claude Max',
  limits: [{ name: '5 hours', used: 42, resetsAt: minutesAgo(-90) }],
  measuredAt: minutesAgo(minutes),
  places: [{ nodeId: 'desk', provider: 'claude', state: 'read', checkedAt: minutesAgo(minutes) }],
});

const listOf = (account: AgentAccount) => ({ items: [account], without: [], problems: [] });

let remove: () => Promise<void>;

async function open() {
  remove = await drawInBrowser(<Panel />, 400, 600);
  await shell.show({ hub: hub.url, panelOpening: { part: 'now', times: 1 } });
  await hub.connect();
  await doing(() => undefined);
}

afterEach(async () => {
  await remove();
});

test('it shows what is on, how full the phone is, and wakes a computer', async () => {
  const battery = { level: 82, charging: false, measuredAt: minutesAgo(3) };
  const helpers = { chance: 'likely', helpers: ['desk'] } as const;
  const isOff = { os: 'linux', online: false } as const;
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'here', os: 'macos', current: true }),
      createDevice({ id: 'phone', battery }),
      createDevice({ id: 'tower', ...isOff, networkCards: [wiredCard], wakeHelp: helpers }),
      createDevice({ id: 'shelf', ...isOff }),
    ],
  });
  hub.answer('post', '/devices/{deviceId}/wake', () => undefined);
  await open();
  expect(pageText()).toContain('82%');
  expect(pageText()).toContain('1 more is off');
  expect(pageText()).not.toContain('shelf');
  expect(findNamed(/^here/)).toBeUndefined();
  await pressNamed(/^Wake tower/);
  expect(asked('/devices/tower/wake')).toBe(1);
  await pressNamed(/^phone, online/);
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith({
    category: 'devices',
    deviceId: 'phone',
  });
  await pressNamed('1 more is off');
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith('page devices');
});

test('limits that are fresh are shown without asking a computer', async () => {
  hub.answer('get', '/agent-accounts', listOf(accountRead(3)));
  await open();
  expect(pageText()).toContain('Claude Code · Max');
  expect(pageText()).toContain('Read 3 min ago');
  expect(pageText()).toContain('42% used');
  expect(asked('/agent-account-checks')).toBe(0);
});

test('limits that are old are asked for again', async () => {
  let known = listOf(accountRead(40));
  hub.answer('get', '/agent-accounts', () => known);
  hub.answer('post', '/agent-account-checks', () => {
    known = listOf(accountRead(0));
    return known;
  });
  await open();
  await waitFor(() => expect(pageText()).toContain('Read just now'));
  expect(asked('/agent-account-checks')).toBeGreaterThan(0);
});

test('devices that do not load are named, and the rest stays', async () => {
  hub.fail('get', '/devices', 500, { detail: 'broken' });
  hub.answer('get', '/agent-accounts', listOf(accountRead(1)));
  await open();
  await doing(() => undefined);
  expect(pageText()).toContain('Did not load: devices');
  expect(pageText()).toContain('No agent works right now.');
  expect(pageText()).toContain('42% used');
});
