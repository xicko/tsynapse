import type { AgentArtifact, AgentSession, ReviewArtifactsInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { screenFor } from '@/features/services/opened-message';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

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

afterEach(restoreWindow);

beforeEach(() => {
  session = agents.session({ state: 'idle' });
  agents.write(session, { text: 'First' }, { text: 'I wrote a plan' }, { text: 'Last' });
  hub.answer('get', '/agent-sessions/{sessionId}/artifacts', () => ({ items: left }));
  hub.answer('get', '/agent-artifacts', () => ({ items: left.filter((one) => !one.reviewed) }));
  hub.answer('put', '/agent-artifacts/reviewed', ({ body }) => {
    const { ids = [], contentIds = [], through } = body as ReviewArtifactsInputBody;
    const isMarked = ({ id, contentId = '' }: AgentArtifact) =>
      through !== undefined || ids.includes(id) || contentIds.includes(contentId);
    left = left.map((one) => (isMarked(one) ? { ...one, reviewed: true } : one));
    agents.change(session, { artifacts: counted() });
    return undefined;
  });
});

test('the list has what the agent made, and an opened page is reviewed', async () => {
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
  await press('Artifacts, 1 to look at');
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
  await press('Artifacts, 2 to look at');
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
  await press('Artifacts, 2 to look at');
  await press('Mark all as reviewed');
  expect(await button('Back to the conversation')).toBeOnTheScreen();
  expect(reviews()).toEqual([{ sessionId: session.id, through: idOf(804) }]);
});

test('a row leads to its place in the conversation', async () => {
  const app = await openWith(artifact(805, {}));
  await press('Artifacts, 1 to look at');
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ view: 'artifacts' }));
  await press('More for The plan');
  await press('Show in the conversation');
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ at: '2' }));
  expect(await button('Artifacts, 1 to look at')).toBeOnTheScreen();
  expect(reviews()).toEqual([]);
});

test('without anything nothing leads to the list, until the first one comes', async () => {
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Last')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Artifacts/ })).toBeNull();
  left = [artifact(806, {})];
  agents.change(session, { artifacts: counted() });
  act(() => agents.announce(session));
  expect(await button('Artifacts, 1 to look at')).toBeOnTheScreen();
  expect(screen.getByText('Last')).toBeOnTheScreen();
});

test('a picture that stood on the screen in the conversation is reviewed', async () => {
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
  await waitFor(() => expect(reviews()).toEqual([{ contentIds: [picture] }]));
});

test('what nobody opened stands in one list over all sessions, and a page leaves it', async () => {
  const pageId = idOf(903);
  hub.answer('get', '/agent-pages/{pageId}', {
    id: pageId,
    sessionId: session.id,
    title: 'The plan',
    sizeBytes: 20,
    markdown: true,
    createdAt: new Date().toISOString(),
  });
  hub.respond('get', '/agent-attachments/{attachmentId}/content', () => new Response('# Two ways'));
  left = [
    artifact(812, { kind: 'document', contentId: pageId, sessionTitle: 'Repair the cart' }),
    artifact(811, { title: 'The shelves', sessionId: idOf(77), sessionTitle: 'Count them' }),
  ];
  const app = await agents.open('/agents');
  fireEvent.press(await tab('Artifacts, 2'));
  expect(await button(/^The shelves, Page · Count them · /)).toBeOnTheScreen();
  await press(/^The plan, Document · Repair the cart · /);
  expect(await screen.findByText('Two ways')).toBeOnTheScreen();
  expect(app.getPathname()).toBe(`/agents/pages/${session.id}/${pageId}`);
  act(() => router.back());
  expect(await tab('Artifacts, 1')).toBeSelected();
  await waitFor(() => expect(screen.queryByText('The plan')).not.toBeOnTheScreen());
});

test('both lists show what comes while they are open', async () => {
  const more = artifact(818, { title: 'The shelves' });
  const comes = () => {
    left = [more, ...left];
    act(() => {
      hub.publish({ type: 'agent.artifacts.updated', data: { sessionId: session.id } });
    });
  };
  await openWith(artifact(817, {}));
  await press('Artifacts, 1 to look at');
  expect(await button(/^The plan, Page/)).toBeOnTheScreen();
  comes();
  expect(await button(/^The shelves, Page/)).toBeOnTheScreen();
  left = [artifact(817, {})];
  act(() => router.replace('/agents?tab=artifacts'));
  expect(await tab('Artifacts, 1')).toBeSelected();
  comes();
  expect(await tab('Artifacts, 2')).toBeSelected();
  expect(await button(/^The shelves, Page/)).toBeOnTheScreen();
});

test('in a wide window the page opens beside the list', async () => {
  resizeWindow(1440);
  const pageId = idOf(904);
  hub.answer('get', '/agent-pages/{pageId}', {
    id: pageId,
    sessionId: session.id,
    title: 'The plan',
    sizeBytes: 20,
    markdown: true,
    createdAt: new Date().toISOString(),
  });
  hub.respond('get', '/agent-attachments/{attachmentId}/content', () => new Response('# Two ways'));
  left = [artifact(816, { kind: 'document', contentId: pageId }), artifact(810, { title: 'B' })];
  const app = await agents.open('/agents?tab=artifacts');
  await press(/^The plan, Document/);
  expect(await screen.findByText('Two ways')).toBeOnTheScreen();
  expect(app.getSearchParams()).toEqual({ tab: 'artifacts', show: session.id, page: pageId });
  expect(await button(/^B, Page/)).toBeOnTheScreen();
});

test('the list over all sessions is marked at once and says when nothing is left', async () => {
  left = [artifact(814, {}), artifact(813, { title: 'Another' })];
  await agents.open('/agents?tab=artifacts');
  await press('Mark all as reviewed');
  expect(await screen.findByText('Nothing to review')).toBeOnTheScreen();
  expect(reviews()).toEqual([{ through: idOf(814) }]);
});

test('a row of the list over all sessions leads to its place in the conversation', async () => {
  left = [artifact(815, {})];
  const app = await agents.open('/agents?tab=artifacts');
  await press('More for The plan');
  await press('Show in the conversation');
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(app.getSearchParams()).toMatchObject({ at: '2' });
  expect(reviews()).toEqual([]);
});

test('a hub from before says that it needs an update', async () => {
  hub.fail('get', '/agent-artifacts', 404);
  await agents.open('/agents?tab=artifacts');
  expect(await screen.findByText(hubNeedsUpdate.title)).toBeOnTheScreen();
});

test('a message about what an agent left leads there', () => {
  const push = { category: 'agents', shows: 'artifacts', sessionId: session.id };
  const params = { sessionId: session.id, view: 'artifacts' };
  expect(screenFor(push)).toEqual({ pathname: '/agents/[sessionId]', params });
  expect(screenFor({ category: 'agents', shows: 'review' })).toEqual({
    pathname: '/agents',
    params: { tab: 'artifacts' },
  });
});

test('the button of the widget leads to the page that starts an agent', () => {
  expect(screenFor({ category: 'agents', shows: 'start' })).toBe('/agents/start');
});
