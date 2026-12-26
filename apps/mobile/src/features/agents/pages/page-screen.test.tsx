import type { AgentPage } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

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
  expect(await screen.findByText(/The computer is away/)).toBeOnTheScreen();
  expect(hub.countOf('get', '/agent-pages/{pageId}')).toBe(0);
});

test('a page that the computer does not give says why', async () => {
  hub.fail('post', '/agent-sessions/{sessionId}/pages', 403, {
    detail: 'only a page in the folder of the session can be shown',
  });
  await openAnswer(`Look at ${address}`);
  fireEvent.press(await screen.findByRole('link', { name: address }));
  expect(await screen.findByText('Could not get the page')).toBeOnTheScreen();
  expect(screen.getByText(/only a page in the folder of the session/)).toBeOnTheScreen();
});

test('a wide window shows the page over the chat and goes back to it', async () => {
  resizeWindow(1280);
  const opened = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  hub.answer('get', '/agent-pages/{pageId}', page());
  const session = agents.session({ state: 'idle' });
  const app = await agents.open(`/agents?show=${session.id}&page=${pageId}`);
  await waitFor(() => expect(view()).toBeTruthy());
  fireEvent.press(screen.getByRole('button', { name: 'Open in the browser' }));
  expect(opened).toHaveBeenCalledWith(`${hub.url}/api/v1/agent-pages/${pageId}/view`);
  fireEvent.press(screen.getByRole('button', { name: 'Back to the agent' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${session.id}`));
  expect(screen.queryByTestId('web view')).toBeNull();
});
