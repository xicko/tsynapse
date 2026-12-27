import {
  act,
  fireEvent,
  screen,
  waitFor,
  waitForElementToBeRemoved,
} from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { answerAsConnected, openShellTab, phone } from '@/testing/open-shell-tab';

const hub = installFakeHub();
const inputPath = '/devices/{deviceId}/adb/input';
const connectPath = '/devices/{deviceId}/adb/connect';

const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));
const inputs = () =>
  hub.requests
    .filter(({ path }) => path === `/devices/${phone.id}/adb/input`)
    .map(({ body }) => body);
const accept = () => new Response(null, { status: 204 });

beforeEach(() => {
  answerAsConnected(hub);
  hub.respond('post', inputPath, accept);
});

test('keys and swipes go through the input operation, never as shell text', async () => {
  await openShellTab(hub, 'Actions');
  press('Lock');
  await waitFor(() => expect(inputs()).toEqual([{ kind: 'key', key: 'SLEEP' }]));
  press('Swipe up');
  await waitFor(() => expect(inputs()).toHaveLength(2));
  expect(inputs()[1]).toMatchObject({ kind: 'swipe', x: 400, y: 1000, toX: 400, toY: 300 });
  expect(hub.countOf('post', '/devices/{deviceId}/adb/commands')).toBe(0);
});

test('fast presses are sent one at a time in their order', async () => {
  let running = 0;
  let mostAtOnce = 0;
  const slow = createGate();
  hub.respond('post', inputPath, async () => {
    running++;
    mostAtOnce = Math.max(mostAtOnce, running);
    await slow.pass();
    running--;
    return accept();
  });
  await openShellTab(hub, 'Actions');
  press('Arrow up');
  press('Enter');
  press('Go back');
  press('Home');
  expect(await screen.findByText('Sending, 4 waiting…')).toBeOnTheScreen();
  slow.open();
  await waitFor(() => expect(inputs()).toHaveLength(4));
  await waitForElementToBeRemoved(() => screen.queryByText(/^Sending/));
  expect(inputs()).toEqual(
    ['DPAD_UP', 'ENTER', 'BACK', 'HOME'].map((key) => ({ kind: 'key', key })),
  );
  expect(mostAtOnce).toBe(1);
});

test('after a failure the presses that waited are dropped, not played later', async () => {
  const failing = createGate();
  hub.respond('post', inputPath, async () => {
    await failing.pass();
    return Response.json(
      { detail: 'no node that can run ADB is connected' },
      { status: 503, headers: { 'content-type': 'application/problem+json' } },
    );
  });
  await openShellTab(hub, 'Actions');
  press('Volume up');
  press('Volume up');
  press('Home');
  await waitFor(() => expect(failing.wasReached()).toBe(true));
  failing.open();
  expect(await screen.findByText('Not sent')).toBeOnTheScreen();
  expect(
    screen.getByText('no node that can run ADB is connected (2 more were not sent)'),
  ).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(5_000));
  expect(inputs()).toHaveLength(1);
  expect(screen.queryByText(/^Sending/)).toBeNull();

  hub.respond('post', inputPath, accept);
  press('Home');
  await waitFor(() => expect(inputs()).toHaveLength(2));
});

test('a device that does not answer does not collect an endless queue', async () => {
  hub.answer('post', inputPath, () => new Promise<never>(() => undefined));
  await openShellTab(hub, 'Actions');
  for (let count = 0; count < 30; count++) press('Arrow down');
  expect(await screen.findByText('Sending, 20 waiting…')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(91_000));
  expect(screen.getByText('Not confirmed')).toBeOnTheScreen();
  expect(screen.queryByText(/^Sending/)).toBeNull();
  expect(inputs()).toHaveLength(1);
});

describe('the line about the connection', () => {
  const connections = '/adb/connections';
  const atOnce = { timeout: 500 };

  test('follows a key that made the hub connect', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 503, { detail: 'not yet' });
    hub.respond('post', inputPath, () => {
      answerAsConnected(hub);
      return accept();
    });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('not yet')).toBeOnTheScreen();
    press('Lock');
    expect(await screen.findByText('Connected through desk', {}, atOnce)).toBeOnTheScreen();
    const reads = hub.countOf('get', connections);
    press('Home');
    await waitFor(() => expect(inputs()).toHaveLength(2));
    await waitForElementToBeRemoved(() => screen.queryByText(/^Sending/));
    expect(hub.countOf('get', connections)).toBe(reads);
  });

  test('is read again after a key that failed', async () => {
    hub.respond('post', inputPath, () => {
      hub.answer('get', connections, { items: [] });
      hub.fail('post', connectPath, 503, { detail: 'not yet' });
      return Response.json(
        { detail: 'the device is not ready for ADB yet' },
        { status: 503, headers: { 'content-type': 'application/problem+json' } },
      );
    });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    press('Lock');
    expect(await screen.findByText('not yet', {}, atOnce)).toBeOnTheScreen();
  });
});
