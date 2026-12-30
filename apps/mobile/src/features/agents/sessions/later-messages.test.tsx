import { onlineManager } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { storage } from '@/storage/storage';
import { json, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { holdThenFail } from '@/testing/hold-then-fail';

import { installFakeAgents } from '../testing/fake-agents';
import { openGlance } from '../testing/message-field';

const agents = installFakeAgents();
const { hub } = agents;
const messagesPath = '/agent-sessions/{sessionId}/messages';
const waits = /^\d waits? for the hub$/;
const day = 24 * 60 * 60_000;

type Sent = { readonly key: string | null; readonly body: unknown };
let sent: Sent[];

const setOnline = (online: boolean) => act(() => onlineManager.setOnline(online));
const field = () => screen.findByLabelText('Message to the agent');
const kept = () => storage.getAllKeys().filter((key) => key.startsWith('waiting-change/'));

async function write(text: string) {
  fireEvent.changeText(await field(), text);
  fireEvent.press(screen.getByRole('button', { name: 'Send the message' }));
}

beforeEach(() => {
  sent = [];
  hub.respond('post', messagesPath, ({ headers, body }) => {
    sent.push({ key: headers.get('Idempotency-Key'), body });
    return json(202, { queued: false });
  });
});

afterEach(() => setOnline(true));

async function openSession() {
  const session = agents.session({ state: 'idle' });
  const app = await agents.open(`/agents/${session.id}`);
  await field();
  return { session, app };
}

test('messages written offline wait, survive the end of the app and go out in order', async () => {
  const { session, app } = await openSession();
  setOnline(false);
  await write('first');
  expect(await screen.findByRole('button', { name: waits })).toBeOnTheScreen();
  await waitFor(async () => expect((await field()).props['value']).toBe(''));
  await write('second');
  await openGlance(waits);
  expect(await screen.findByText(/^Waits for the hub, for at most 24 hours\./)).toBeOnTheScreen();
  expect(await screen.findByText('second')).toBeOnTheScreen();
  expect(sent).toHaveLength(0);
  expect(kept()).toHaveLength(2);

  app.unmount();
  setOnline(true);
  await agents.open(`/agents/${session.id}`);
  await waitFor(() =>
    expect(sent.map(({ body }) => body)).toEqual([{ text: 'first' }, { text: 'second' }]),
  );
  await waitFor(() => expect(screen.queryByText('first')).not.toBeOnTheScreen());
  expect(kept()).toHaveLength(0);
});

const leave = () => act(() => router.replace('/agents'));

test('a message that fails after its page was left says so', async () => {
  await openSession();
  const answer = holdThenFail(hub, 'post', messagesPath, 'The hub could not save it.');
  await write('Count again');
  await waitFor(() => expect(answer.wasReached()).toBe(true));
  leave();
  answer.open();
  expect(await screen.findByText('Message not sent')).toBeOnTheScreen();
  expect(screen.getByText('The hub could not save it.')).toBeOnTheScreen();
});

test('a message that loses the hub after its page was left goes out later', async () => {
  await openSession();
  const connection = createGate();
  let isFirst = true;
  hub.respond('post', messagesPath, async ({ headers, body }) => {
    sent.push({ key: headers.get('Idempotency-Key'), body });
    if (!isFirst) return json(202, { queued: false });
    isFirst = false;
    await connection.pass();
    throw new TypeError('Network request failed');
  });
  await write('Count again');
  await waitFor(() => expect(sent).toHaveLength(1));
  leave();
  connection.open();
  await waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[0]).toEqual(sent[1]);
});

test('a message whose answer is lost waits and is sent again with the same key', async () => {
  await openSession();
  let lost = true;
  hub.respond('post', messagesPath, ({ headers, body }) => {
    sent.push({ key: headers.get('Idempotency-Key'), body });
    if (!lost) return json(202, { queued: false });
    lost = false;
    throw new TypeError('Network request failed');
  });
  await write('only once');
  await waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[0]).toEqual(sent[1]);
  expect(sent[0]?.key).toEqual(expect.any(String));
  expect(screen.queryByText('Message: not confirmed')).toBeNull();
  await waitFor(async () => expect((await field()).props['value']).toBe(''));
});

test('a message that waits can be taken back into the field', async () => {
  await openSession();
  setOnline(false);
  await write('wrong');
  await write('right');
  await openGlance(waits);
  fireEvent.press(await screen.findByRole('button', { name: 'Take back: wrong' }));
  await waitFor(async () => expect((await field()).props['value']).toBe('wrong'));
  expect(kept()).toHaveLength(1);
  setOnline(true);
  await waitFor(() => expect(sent.map(({ body }) => body)).toEqual([{ text: 'right' }]));
});

test('a message that is taken back on its way arrives once when it is sent again', async () => {
  await openSession();
  let isLost = true;
  hub.respond('post', messagesPath, ({ headers, body }) => {
    sent.push({ key: headers.get('Idempotency-Key'), body });
    if (isLost) throw new TypeError('Network request failed');
    return json(202, { queued: false });
  });
  await write('only once');
  await waitFor(() => expect(sent).toHaveLength(2));
  await openGlance(waits);
  fireEvent.press(await screen.findByRole('button', { name: 'Take back: only once' }));
  expect(await screen.findByText('The agent may have it already')).toBeOnTheScreen();
  await waitFor(async () => expect((await field()).props['value']).toBe('only once'));
  setOnline(false);
  fireEvent.press(screen.getByRole('button', { name: 'Send the message' }));
  expect(await screen.findByRole('button', { name: waits })).toBeOnTheScreen();
  const before = sent.length;
  isLost = false;
  setOnline(true);
  await waitFor(() => expect(sent.length).toBeGreaterThan(before));
  await waitFor(() => expect(kept()).toHaveLength(0));
  expect(await field()).toHaveProp('value', '');
  expect(new Set(sent.map(({ key }) => key)).size).toBe(1);
});

test('a refused message goes out under a new key', async () => {
  await openSession();
  let isRefused = true;
  hub.respond('post', messagesPath, ({ headers, body }) => {
    sent.push({ key: headers.get('Idempotency-Key'), body });
    if (!isRefused) return json(202, { queued: false });
    isRefused = false;
    return problem(409, { detail: 'this message was taken back or never delivered' });
  });
  await write('once more');
  expect(await screen.findByText(/taken back or never delivered/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Send the message' }));
  await waitFor(async () => expect((await field()).props['value']).toBe(''));
  expect(new Set(sent.map(({ key }) => key)).size).toBe(2);
});

test('a refused or an old message comes back into the field and says why', async () => {
  await openSession();
  setOnline(false);
  await write('too late');
  hub.respond('post', messagesPath, () => problem(409, { detail: 'the agent is gone' }));
  setOnline(true);
  expect(await screen.findByText('Message not sent')).toBeOnTheScreen();
  expect(screen.getByText(/^the agent is gone\.? It is back/)).toBeOnTheScreen();
  await waitFor(async () => expect((await field()).props['value']).toBe('too late'));

  setOnline(false);
  await write('of yesterday');
  const asked = hub.countOf('post', messagesPath);
  jest.setSystemTime(Date.now() + day + 1);
  setOnline(true);
  expect(await screen.findByText(/^The hub did not answer for 24 hours\./)).toBeOnTheScreen();
  expect(hub.countOf('post', messagesPath)).toBe(asked);
});
