import type { AgentAccount } from '@tsynapse/api';
import { act, waitFor } from '@testing-library/react-native';

import type * as FakeShell from '@/testing/fake-shell';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';
import { findNamed, pageText, pressNamed } from '@/testing/find-in-browser';
import { createGate } from '@/testing/gate';

import { Panel } from './panel';

jest.mock('@/testing/open-app', () => ({ openApp: jest.fn() }));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();
const { hub } = installFakeAgents();

const settings = { alertsEnabled: true, wakeEnabled: true, updatedAt: new Date(0).toISOString() };
const account: AgentAccount = {
  id: 'a',
  provider: 'claude',
  plan: 'Claude Max',
  limits: [{ name: '5 hours', used: 42 }],
  measuredAt: new Date().toISOString(),
  places: [],
};

let remove: () => Promise<void>;

async function open(part: 'now' | 'copied') {
  remove = await drawInBrowser(<Panel />, 400, 600);
  await shell.show({ hub: hub.url, panelOpening: { part, times: 1 } });
  await doing(() => undefined);
}

beforeEach(() => {
  hub.answer('get', '/devices', { items: [createDevice({ id: 'phone' })] });
});

afterEach(async () => {
  await remove();
});

test('limits that take long are named, and the devices come below them', async () => {
  const answer = createGate();
  hub.answer('get', '/agent-accounts', async () => {
    await answer.pass();
    return { items: [account], without: [], problems: [] };
  });
  await open('now');
  await waitFor(() => expect(pageText()).toContain('Loading limits and devices…'));
  expect(pageText()).toContain('No agent works right now.');
  expect(findNamed(/^phone/)).toBeUndefined();
  await doing(answer.open);
  await waitFor(() => expect(pageText()).toContain('42% used'));
  expect(findNamed(/^phone/)).toBeDefined();
  expect(pageText()).not.toContain('Loading');
});

test('devices that take long are named below the limits', async () => {
  const answer = createGate();
  hub.answer('get', '/agent-accounts', { items: [account], without: [], problems: [] });
  hub.answer('get', '/devices', async () => {
    await answer.pass();
    return { items: [] };
  });
  await open('now');
  await waitFor(() => expect(pageText()).toContain('Loading devices…'));
  expect(pageText()).toContain('42% used');
  await doing(answer.open);
  await waitFor(() => expect(pageText()).toContain('No other device is in your tailnet.'));
});

test('without an account it says so', async () => {
  await open('now');
  await waitFor(() => expect(pageText()).toContain('No account with limits is known.'));
});

test('limits that fail leave the devices, also while they are asked for again', async () => {
  hub.fail('get', '/agent-accounts', 500, { detail: 'broken' });
  await open('now');
  await waitFor(() => expect(pageText()).toContain('Did not load: limits'));
  expect(findNamed(/^phone/)).toBeDefined();
  const answer = createGate();
  hub.answer('get', '/agent-accounts', async () => {
    await answer.pass();
    return { items: [account], without: [], problems: [] };
  });
  await pressNamed('Retry');
  await waitFor(() => expect(answer.wasReached()).toBe(true));
  expect(findNamed(/^phone/)).toBeDefined();
  await doing(answer.open);
  await waitFor(() => expect(pageText()).toContain('42% used'));
});

test('the copied texts say that they load, and an error is no missing connection', async () => {
  const answer = createGate();
  hub.answer('get', '/settings', async () => {
    await answer.pass();
    return { ...settings, clipboardShared: true };
  });
  await open('copied');
  await waitFor(() => expect(pageText()).toContain('Looking at your clipboard…'));
  await remove();

  hub.fail('get', '/settings', 500, { detail: 'the disk is full' });
  await open('copied');
  await waitFor(() => expect(pageText()).toContain('Could not load your clipboard'));
  expect(pageText()).toContain('the disk is full');
  expect(pageText()).not.toContain('No connection');
});

test('copied texts that do not load are not called empty', async () => {
  hub.answer('get', '/settings', { ...settings, clipboardShared: true });
  hub.answer('get', '/clips/pins', { items: [] });
  hub.fail('get', '/clips', 500, { detail: 'broken' });
  await open('copied');
  await waitFor(() => expect(pageText()).toContain('Did not load: copied texts'));
  expect(pageText()).toContain('Could not load what you copied.');
  expect(pageText()).not.toContain('is here for a day');
  hub.answer('get', '/clips', { items: [] });
  await pressNamed('Retry');
  await waitFor(() => expect(pageText()).toContain('is here for a day'));
});

test('pinned texts that take long are named, and the copied ones are there', async () => {
  hub.answer('get', '/settings', { ...settings, clipboardShared: true });
  hub.answer('get', '/clips', { items: [] });
  hub.answer('get', '/clips/pins', async () => {
    await createGate().pass();
    return { items: [] };
  });
  jest.useFakeTimers({ advanceTimers: true });
  await open('now');
  await hub.connect();
  await pressNamed('Copied');
  await waitFor(() => expect(pageText()).toContain('is here for a day'));
  expect(pageText()).not.toContain('Still loading');
  await act(() => jest.advanceTimersByTimeAsync(8_500));
  jest.useRealTimers();
  expect(pageText()).toContain('Still loading: pinned texts');
});

test('a hub that goes away is named above what the panel still shows', async () => {
  await open('now');
  await hub.connect();
  jest.useFakeTimers();
  hub.disconnect();
  hub.reachable = false;
  await act(() => jest.advanceTimersByTimeAsync(5_000));
  jest.useRealTimers();
  expect(pageText()).toContain('No connection · as of');
  expect(findNamed(/^phone/)).toBeDefined();
});
