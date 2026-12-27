import type { AgentArtifact, AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const tab = (name: string | RegExp) => screen.findByRole('tab', { name });
const reviews = () =>
  hub.requests.filter(({ path }) => path === '/agent-artifacts/reviewed').map(({ body }) => body);

let session: AgentSession;
let left: AgentArtifact[];

const artifact = (number: number, fields: Partial<AgentArtifact>): AgentArtifact => ({
  id: idOf(number),
  sessionId: session.id,
  kind: 'page',
  title: 'The plan',
  sequence: 2,
  at: new Date().toISOString(),
  reviewed: false,
  ...fields,
});

const counted = () => ({
  count: left.length,
  toReview: left.filter(({ reviewed }) => !reviewed).length,
});

async function openWith(...artifacts: AgentArtifact[]) {
  left = artifacts;
  agents.change(session, { artifacts: counted() });
  return agents.open(`/agents/${session.id}`);
}

beforeEach(() => {
  session = agents.session({ state: 'idle' });
  agents.write(session, { text: 'First' }, { text: 'I wrote a plan' }, { text: 'Last' });
  hub.answer('get', '/agent-sessions/{sessionId}/artifacts', () => ({ items: left }));
  hub.answer('put', '/agent-artifacts/reviewed', ({ body }) => {
    const { ids = [], through } = body as { ids?: string[]; through?: string };
    left = left.map((one) =>
      through !== undefined || ids.includes(one.id) ? { ...one, reviewed: true } : one,
    );
    agents.change(session, { artifacts: counted() });
    return undefined;
  });
});

test('the tab lists what the agent made, and an opened page is reviewed', async () => {
  const pageId = idOf(900);
  hub.answer('get', '/agent-pages/{pageId}', {
    id: pageId,
    sessionId: session.id,
    title: 'The plan',
    sizeBytes: 20,
    markdown: true,
    createdAt: new Date().toISOString(),
  });
  hub.respond('get', '/agent-attachments/{attachmentId}/content', () => new Response('# Two ways'));
  const app = await openWith(
    artifact(801, { kind: 'document', contentId: pageId }),
    artifact(802, { kind: 'file', title: 'report.pdf', recipient: 'phone', reviewed: true }),
  );
  expect(await tab('Chat')).toBeSelected();
  fireEvent.press(await tab('Artifacts, 1'));
  expect(await button(/^report\.pdf, File for phone · /)).toBeOnTheScreen();
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ view: 'artifacts' }));
  await press(/^The plan, Document · .*, to review$/);
  expect(await screen.findByText('Two ways')).toBeOnTheScreen();
  expect(app.getPathname()).toBe(`/agents/pages/${session.id}/${pageId}`);
  await waitFor(() => expect(reviews()).toEqual([{ contentIds: [pageId] }]));
});

test('a page counts as opened when it is on the screen, not when it was pressed', async () => {
  const pageId = idOf(905);
  const answer = {
    id: pageId,
    sessionId: session.id,
    title: 'The plan',
    sizeBytes: 20,
    createdAt: new Date().toISOString(),
  };
  hub.fail('post', '/agent-sessions/{sessionId}/pages', 422);
  hub.answer('get', '/agent-pages/{pageId}', answer);
  await openWith(artifact(809, { address: '~/plan.html' }), artifact(808, { title: 'Other' }));
  fireEvent.press(await tab('Artifacts, 2'));
  await press(/^The plan, Page/);
  expect(await screen.findByText('Could not get the page')).toBeOnTheScreen();
  expect(reviews()).toEqual([]);
  hub.answer('post', '/agent-sessions/{sessionId}/pages', answer);
  await press('Retry');
  const view = await screen.findByTestId('web view');
  expect(reviews()).toEqual([]);
  act(() => fireEvent(view, 'load'));
  await waitFor(() => expect(reviews()).toEqual([{ contentIds: [pageId] }]));
});

test('everything can be marked at once, only up to what was seen', async () => {
  await openWith(artifact(804, {}), artifact(803, { title: 'Another' }));
  fireEvent.press(await tab('Artifacts, 2'));
  await press('Mark all as reviewed');
  expect(await tab('Artifacts')).toBeSelected();
  expect(reviews()).toEqual([{ sessionId: session.id, through: idOf(804) }]);
});

test('a row leads to its place in the chat', async () => {
  const app = await openWith(artifact(805, {}));
  fireEvent.press(await tab('Artifacts, 1'));
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ view: 'artifacts' }));
  await press('More for The plan');
  await press('Show in the chat');
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ at: '2' }));
  expect(await tab('Chat')).toBeSelected();
  expect(reviews()).toEqual([]);
});

test('without anything there are no tabs, until the first one comes', async () => {
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Last')).toBeOnTheScreen();
  expect(screen.queryByRole('tab')).toBeNull();
  left = [artifact(806, {})];
  agents.change(session, { artifacts: counted() });
  act(() => agents.announce(session));
  expect(await tab('Artifacts, 1')).toBeOnTheScreen();
  expect(screen.getByText('Last')).toBeOnTheScreen();
});

test('a picture that stood on the screen in the chat is reviewed', async () => {
  const picture = idOf(901);
  agents.write(session, {
    kind: 'picture',
    text: 'The page now',
    attachments: [{ id: picture, name: 'a.png', mediaType: 'image/png', sizeBytes: 2_048 }],
  });
  await openWith(
    artifact(807, { kind: 'picture', title: 'The page now', contentId: picture }),
    artifact(808, { title: 'Never shown', contentId: idOf(902) }),
  );
  expect(await screen.findByText('The page now')).toBeOnTheScreen();
  await waitFor(() => expect(reviews()).toEqual([{ contentIds: [picture] }]), { timeout: 3_000 });
});
