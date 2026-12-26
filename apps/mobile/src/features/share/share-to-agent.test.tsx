import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { File, Paths } from 'expo-file-system';
import type { PickedDocument, SharedContent } from 'tsynapse-native';

import { savedDrafts } from '@/drafts/draft-store';
import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { installFakeAttachments } from '@/features/agents/testing/fake-attachments';
import { phone, resetPhone } from '@/testing/fake-phone';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const agents = installFakeAgents();
const { hub } = agents;
const attachments = installFakeAttachments(hub);

const link = 'https://example.test/page';

beforeEach(resetPhone);

async function documentWith(name: string, text: string): Promise<PickedDocument> {
  const file = new File(Paths.cache, name);
  await file.write(text);
  return {
    uri: file.uri,
    name,
    mediaType: 'text/plain',
    sizeBytes: text.length,
    modifiedAt: null,
    lasts: false,
  };
}

function share(part: Partial<SharedContent>) {
  phone.shared.push({
    files: [],
    leftOut: 0,
    title: null,
    text: null,
    isCut: false,
    target: null,
    ...part,
  });
  act(() => phone.sharedListeners.forEach((listener) => listener()));
}

const choose = async (name: RegExp) => fireEvent.press(await screen.findByRole('button', { name }));

const written = () => hub.requests.filter(({ method }) => method !== 'GET').map(({ path }) => path);

async function openWithAgents() {
  const session = agents.session({ title: 'Repair the shop', state: 'idle' });
  const app = await agents.open('/agents');
  await screen.findByText('Repair the shop');
  return { session, app };
}

test('a link goes into the message of a recent agent and is not sent', async () => {
  const { session, app } = await openWithAgents();
  share({ text: link });
  expect(await screen.findByText('Where should it go?')).toBeOnTheScreen();
  await choose(/^Repair the shop, desk · shop · Your turn/);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(await screen.findByLabelText('Message to the agent')).toHaveDisplayValue(link);
  expect(savedDrafts()).toEqual({ [`${hub.url}/agent/${session.id}`]: link });
  expect(written()).toEqual([]);
});

test('files and the words with them go into the first prompt of a new agent', async () => {
  const { app } = await openWithAgents();
  share({ files: [await documentWith('log.txt', 'it broke')], text: 'Look at this' });
  await choose(/^New agent/);
  await waitFor(() => expect(app.getPathname()).toBe('/agents/start'));
  expect(await screen.findByLabelText('What should it do?')).toHaveDisplayValue('Look at this');
  expect(await screen.findByLabelText('Remove log.txt')).toBeOnTheScreen();
  await waitFor(() => expect(attachments.known.received).toHaveLength(1));
  expect(attachments.known.received[0]?.name).toBe('log.txt');
  expect(written()).toEqual(['/agent-attachments']);
});

test('a picture and its words can be asked about, and nothing is sent before Ask', async () => {
  hub.answer('get', '/agent-question-choices', {
    items: [{ nodeId: 'desk', provider: 'claude', left: 62, effort: 'low', reason: 'it has room' }],
    obstacles: [],
  });
  const answer = agents.session({ title: 'What broke?', directory: '', question: true });
  hub.answer('post', '/agent-sessions', { items: [answer] });
  const { app } = await openWithAgents();
  share({ files: [await documentWith('log.txt', 'it broke')], text: 'What broke?' });
  await choose(/^Ask, /);
  expect(await screen.findByLabelText('Your question')).toHaveDisplayValue('What broke?');
  expect(await screen.findByLabelText('Remove log.txt')).toBeOnTheScreen();
  await screen.findByText('Claude Code on desk, 62% left');
  await waitFor(() => expect(screen.getByLabelText('Ask')).toBeEnabled());
  expect(written()).not.toContain('/agent-sessions');
  fireEvent.press(screen.getByLabelText('Ask'));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${answer.id}`));
  const asked = hub.requests.filter(
    ({ method, path }) => method === 'POST' && path === '/agent-sessions',
  );
  expect(asked.map(({ body }) => body)).toEqual([
    {
      prompt: 'What broke?',
      targets: [{ nodeId: 'desk', provider: 'claude', question: true, effort: 'low' }],
      attachments: [attachments.known.received[0]?.id],
    },
  ]);
  expect(savedDrafts()).toEqual({});
  expect(useAttachmentStore.getState().byDraft).toEqual({});
});

test('the notes and the files stay one press away, and get no words that came with a file', async () => {
  const { app } = await openWithAgents();
  share({ text: link });
  await choose(/^Notes/);
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  expect(screen.getByLabelText('Message')).toHaveDisplayValue(link);

  share({ files: [await documentWith('log.txt', 'it broke')], text: 'Look at this' });
  await choose(/^Files/);
  expect(await screen.findByText('Upload files')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/storage');
  expect(savedDrafts()).toEqual({ [`${hub.url}/note`]: link });
});

test('an agent without its worktree cannot take a message and is not offered', async () => {
  agents.session({
    title: 'Without a folder',
    state: 'stopped',
    worktree: { from: 'main', directory: '/work/shop-1', removed: true },
  });
  await openWithAgents();
  share({ text: link });
  await screen.findByRole('button', { name: /^New agent/ });
  expect(screen.queryByRole('button', { name: /^Without a folder, desk · shop/ })).toBeNull();
});

test('a share that starts the app asks the hub whether there are agents', async () => {
  const session = agents.session({ title: 'Repair the shop', state: 'idle' });
  phone.shared = [{ files: [], leftOut: 0, title: null, text: link, isCut: false, target: null }];
  const app = await agents.open('/devices');
  await choose(/^Repair the shop, desk · shop/);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(await screen.findByLabelText('Message to the agent')).toHaveDisplayValue(link);
});

test('what was shared is let go when the question is closed', async () => {
  const { app } = await openWithAgents();
  share({ text: link });
  await screen.findByRole('button', { name: /^New agent/ });
  fireEvent.press(screen.getByRole('button', { name: 'Close' }));
  await waitFor(() => expect(screen.queryByText('Where should it go?')).not.toBeOnTheScreen());
  expect(app.getPathname()).toBe('/agents');
  expect(savedDrafts()).toEqual({});
});
