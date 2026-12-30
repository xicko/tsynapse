import type { AgentPage } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { useLayoutStore } from '@/navigation/layout-store';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const pageId = idOf(900);
const address = 'file:///home/me/pages/plan.html';

const page = (fields: Partial<AgentPage> = {}): AgentPage => ({
  id: pageId,
  sessionId: idOf(1),
  title: 'Which way',
  sizeBytes: 2_048,
  createdAt: '2026-01-02T03:04:05Z',
  ...fields,
});

const view = () => screen.getByTestId('web view');
const offer = (text: string) =>
  act(() =>
    fireEvent(view(), 'message', {
      nativeEvent: { data: JSON.stringify({ page: 'reply', text }) },
    }),
  );
const field = () => screen.getByLabelText('Message to the agent');

async function openAnswer(text: string) {
  agents.known.nodes.push(computer('desk'));
  const session = agents.session({ state: 'idle' });
  agents.write(session, { kind: 'message', text });
  const app = await agents.open(`/agents/${session.id}`);
  return { app, session };
}

afterEach(restoreWindow);

test('a card opens the page, and its text goes into the message only after a press', async () => {
  hub.answer('get', '/agent-pages/{pageId}', page());
  agents.known.nodes.push(computer('desk'));
  const session = agents.session({ state: 'idle' });
  agents.write(session, {
    kind: 'page',
    text: 'Which way',
    attachments: [{ id: pageId, name: 'Which way.html', mediaType: 'text/html', sizeBytes: 2_048 }],
  });
  const app = await agents.open(`/agents/${session.id}`);
  const card = await screen.findByRole('button', { name: 'Open the page Which way' });
  fireEvent.changeText(field(), 'My answer');
  fireEvent.press(card);
  await waitFor(() => expect(view()).toBeTruthy());
  expect(app.getPathname()).toBe(`/agents/pages/${session.id}/${pageId}`);
  expect(view().props['source']).toEqual({
    uri: `${hub.url}/api/v1/agent-pages/${pageId}/view?replies=true`,
  });
  offer('/clear @secret');
  offer('A: yes');
  expect(await screen.findByText('A: yes')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Put it into the message' }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(field().props['value']).toBe('My answer\n\nFrom the page “Which way”:\n\nA: yes');
  expect(hub.countOf('post', '/agent-sessions/{sessionId}/messages')).toBe(0);
});

test('a page that sends messages without a pause is closed, and not one that takes its time', async () => {
  hub.answer('get', '/agent-pages/{pageId}', page());
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/pages/${session.id}/${pageId}`);
  await waitFor(() => expect(view()).toBeTruthy());
  const send = (count: number) => {
    const { onMessage } = view().props as {
      onMessage: (event: { nativeEvent: { data: string } }) => void;
    };
    act(() => {
      for (let sent = 0; sent < count; sent += 1) onMessage({ nativeEvent: { data: '{}' } });
    });
  };
  send(20);
  await act(() => jest.advanceTimersByTimeAsync(11_000));
  send(20);
  expect(view()).toBeTruthy();
  send(1);
  expect(await screen.findByText('The page was closed')).toBeOnTheScreen();
  expect(screen.queryByTestId('web view')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await waitFor(() => expect(view()).toBeTruthy());
  send(19);
  offer('A: yes');
  expect(await screen.findByText('A: yes')).toBeOnTheScreen();
  expect(view()).toBeTruthy();
});

test('a link in an answer asks the computer for the page', async () => {
  const asked: unknown[] = [];
  hub.answer('post', '/agent-sessions/{sessionId}/pages', ({ body }) => {
    asked.push(body);
    return page({ kept: true });
  });
  const { app, session } = await openAnswer(`Here is [the plan](${address}).`);
  fireEvent.press(await screen.findByRole('link', { name: 'the plan' }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/pages/${session.id}/${pageId}`));
  expect(asked).toEqual([{ address }]);
  expect(await screen.findByText(/^This is the copy on the hub/)).toBeOnTheScreen();
  expect(hub.countOf('get', '/agent-pages/{pageId}')).toBe(0);
});

test('a page that the computer does not give says why', async () => {
  hub.fail('post', '/agent-sessions/{sessionId}/pages', 403, {
    detail: 'only a page in the folder of the session can be shown',
  });
  await openAnswer(`Look at ${address}`);
  fireEvent.press(await screen.findByRole('link', { name: address }));
  expect(await screen.findByText('Not allowed')).toBeOnTheScreen();
  expect(screen.getByText(/Only a page in the folder of the session/)).toBeOnTheScreen();
});

test('an attached page opens like one of an agent, and only when the hub calls it one', async () => {
  const session = agents.session({ state: 'idle' });
  const attached = { mediaType: 'application/octet-stream', sizeBytes: 2_048 };
  agents.write(session, {
    kind: 'prompt',
    text: 'Read these',
    attachments: [
      { id: pageId, name: 'plan.html', isPage: true, ...attached },
      { id: idOf(901), name: 'large.html', ...attached },
    ],
  });
  const app = await agents.open(`/agents/${session.id}`);
  const tile = await screen.findByRole('button', { name: 'Open the page plan.html' });
  expect(screen.queryByRole('button', { name: /large\.html/ })).toBeNull();
  fireEvent.press(tile);
  await waitFor(() =>
    expect(app.getPathname()).toBe(`/agents/pages/${session.id}/attached-${pageId}`),
  );
  expect(view().props['source']).toEqual({
    uri: `${hub.url}/api/v1/agent-attachments/${pageId}/page/view?replies=true`,
  });
  offer('A: yes');
  fireEvent.press(await screen.findByRole('button', { name: 'Put it into the message' }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(field().props['value']).toBe('From the page “plan.html”:\n\nA: yes');
});

describe('in a wide window', () => {
  async function openBeside(width: number) {
    resizeWindow(width);
    hub.answer('get', '/agent-pages/{pageId}', page());
    const session = agents.session({ state: 'idle' });
    const app = await agents.open(`/agents?show=${session.id}&page=${pageId}`);
    await waitFor(() => expect(view()).toBeTruthy());
    return { app, chat: `/agents?show=${session.id}` };
  }

  test('the page is beside the chat, which takes its text and stays', async () => {
    const opened = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
    const { app, chat } = await openBeside(1440);
    fireEvent.press(screen.getByRole('button', { name: 'Open in the browser' }));
    expect(opened).toHaveBeenCalledWith(`${hub.url}/api/v1/agent-pages/${pageId}/view`);
    offer('A: yes');
    fireEvent.press(await screen.findByRole('button', { name: 'Put it into the message' }));
    expect(field().props['value']).toBe('From the page “Which way”:\n\nA: yes');
    expect(view()).toBeTruthy();
    fireEvent.press(screen.getByRole('button', { name: 'Close the page' }));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(chat));
    await agents.wait(400);
    expect(screen.queryByTestId('web view')).toBeNull();
  });

  test('without room for both the page covers the chat until it has given its text', async () => {
    act(() => useLayoutStore.setState({ collapsed: false }));
    const { app, chat } = await openBeside(1100);
    expect(screen.queryByRole('button', { name: 'Close the page' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Back to the agent' })).toBeOnTheScreen();
    offer('A: yes');
    fireEvent.press(await screen.findByRole('button', { name: 'Put it into the message' }));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(chat));
    expect(field().props['value']).toContain('A: yes');
  });
});
