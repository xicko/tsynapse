import type { AgentArtifact, SaveArtifactInputBody, SavedArtifact } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { json, problem } from '@/testing/fake-hub';

import { isPartOpen } from '../testing/open-part';
import { idOf, installFakeAgents } from '../testing/fake-agents';

import { wordsFor } from './saved-words';

const agents = installFakeAgents();
const { hub } = agents;
const fileId = idOf(900);
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const asked = () =>
  hub.requests.filter(({ path }) => path === '/agent-artifacts/files').map(({ body }) => body);

const artifact = (number: number, fields: Partial<AgentArtifact>): AgentArtifact => ({
  id: idOf(number),
  sessionId: idOf(77),
  sessionTitle: 'Repair the cart',
  kind: 'page',
  title: 'The plan',
  sequence: 2,
  at: new Date().toISOString(),
  reviewed: true,
  contentId: idOf(number + 100),
  ...fields,
});

const made = [
  artifact(803, { title: 'The shelves' }),
  artifact(802, { kind: 'picture', title: 'The cart' }),
  artifact(801, { kind: 'file', title: 'report.pdf', recipient: 'phone' }),
];

const saved = (fields: Partial<SavedArtifact> = {}): SavedArtifact => ({
  state: 'saved',
  name: 'The shelves.html',
  fileId,
  ...fields,
});

beforeEach(() => {
  hub.answer('get', '/agent-artifacts', { items: made });
  hub.answer('get', '/files/{fileId}', {
    id: fileId,
    deviceId: 'desk',
    projectName: 'shop',
    name: 'The shelves.html',
    mediaType: 'text/html',
    sizeBytes: 20,
    sha256: 'a'.repeat(64),
    createdAt: new Date().toISOString(),
  });
});

test('a row goes to Files, and the message opens the copy', async () => {
  hub.answer('post', '/agent-artifacts/files', saved());
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for The shelves');
  await press('Save to Files');
  expect(await screen.findByText('Saved to Files')).toBeOnTheScreen();
  expect(asked()).toEqual([{ id: idOf(803) }]);
  await press('Open');
  expect(await screen.findByText(/^shop/)).toBeOnTheScreen();
});

test('several rows go together, and one that fails is not hidden', async () => {
  hub.respond('post', '/agent-artifacts/files', ({ body }) => {
    const { id } = body as SaveArtifactInputBody;
    if (id === idOf(801))
      return problem(503, { detail: 'tsynapse on the computer is not connected' });
    return json(200, saved({ state: id === idOf(802) ? 'existing' : 'saved' }));
  });
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for The shelves');
  await press('Select');
  expect(await screen.findByText('1 selected')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /, other parts of agents$/ })).toBeNull();
  await press('Select all');
  expect(await screen.findByText('3 selected')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('checkbox', { name: /^report\.pdf/ }));
  await press('Save to Files');
  expect(await screen.findByText('2 are in Files')).toBeOnTheScreen();
  expect(screen.getByText('1 was there already.')).toBeOnTheScreen();
  expect(asked()).toEqual([{ id: idOf(803) }, { id: idOf(802) }]);
  await isPartOpen('Artifacts');

  await press('More for report.pdf');
  await press('Save to Files');
  expect(await screen.findByText('Not saved to Files')).toBeOnTheScreen();
  expect(screen.getByText(/is not connected/)).toBeOnTheScreen();
});

test('an open document is saved as it is, and a slow computer is not silent', async () => {
  const pageId = idOf(903);
  hub.answer('get', '/agent-pages/{pageId}', {
    id: pageId,
    sessionId: idOf(1),
    title: 'Prices',
    sizeBytes: 20,
    createdAt: new Date().toISOString(),
    markdown: true,
  });
  let answer: () => void = () => undefined;
  hub.respond(
    'post',
    '/agent-artifacts/files',
    () =>
      new Promise((resolve) => {
        answer = () => resolve(json(200, saved({ state: 'existing', name: 'Prices.md' })));
      }),
  );
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/pages/${session.id}/${pageId}`);
  await press('Save to Files');
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(await screen.findByText('Saving to Files…')).toBeOnTheScreen();
  act(() => answer());
  expect(await screen.findByText('It is in Files already')).toBeOnTheScreen();
  expect(screen.getByText('Prices.md')).toBeOnTheScreen();
  expect(asked()).toEqual([{ contentId: pageId }]);
});

test('an open page has its actions in one menu on a phone', async () => {
  const pageId = idOf(904);
  hub.answer('get', '/agent-pages/{pageId}', {
    id: pageId,
    sessionId: idOf(1),
    title: 'The shelves',
    sizeBytes: 20,
    createdAt: new Date().toISOString(),
  });
  hub.answer('post', '/agent-artifacts/files', saved());
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/pages/${session.id}/${pageId}`);
  await press('More for The shelves');
  expect(await button('Open in the browser')).toBeOnTheScreen();
  await press('Save to Files');
  expect(await screen.findByText('Saved to Files')).toBeOnTheScreen();
  expect(asked()).toEqual([{ contentId: pageId }]);
});

test('an older hub says that it needs an update', async () => {
  hub.fail('post', '/agent-artifacts/files', 404, { detail: 'no route for POST /api' });
  await agents.open('/agents?tab=artifacts&list=all');
  await press('More for The shelves');
  await press('Save to Files');
  await waitFor(() => expect(screen.getByText(/needs an update for this/)).toBeOnTheScreen());
});

test('the message says what became of each', () => {
  const coming = saved({ state: 'coming', name: 'app.apk' });
  const there = saved({ state: 'existing' });
  const words = (...of: readonly SavedArtifact[]) => wordsFor({ saved: of, problems: [] });
  expect(words(coming)).toMatchObject({ message: 'app.apk comes from its computer.' });
  expect(words({ ...coming, changed: true }).message).toContain('the newer version');
  expect(words(saved({ kept: true })).message).toContain('the copy on the hub');
  expect(words(there)).toMatchObject({ message: there.name, tone: 'info' });
  expect(words({ ...there, kept: true })).toMatchObject({ tone: 'warning' });
  expect(words({ ...there, kept: true }).message).toContain('may be another version');
  expect(words(coming, coming)).toMatchObject({ title: '2 are on their way to Files' });
  expect(words(saved(), there, there, coming)).toMatchObject({
    title: '3 are in Files',
    message: '2 were there already. 1 more is on the way.',
  });
  expect(words(there, coming)).toMatchObject({ title: '1 is in Files' });
  const failed = { saved: [saved()], problems: [new Error('no'), new Error('no')] };
  expect(wordsFor(failed)).toMatchObject({ title: '2 of 3 not saved to Files', tone: 'error' });
  expect(wordsFor({ ...failed, saved: [] })).toMatchObject({
    title: 'Nothing was saved to Files',
  });
});
