import { createApi, type AgentProject, type AgentSession } from '@tsynapse/api';
import { QueryClient } from '@tanstack/react-query';

import type { Pages } from '@/queries/pages';

import { agentKeys } from '../keys';

import { keepNumbers, keepSession } from './kept-sessions';

const at = (minute: number) => `2026-01-02T03:${String(minute).padStart(2, '0')}:00Z`;

const session = (id: string, minute: number, fields: Partial<AgentSession> = {}): AgentSession => ({
  id,
  nodeId: 'desk',
  provider: 'claude',
  directory: '/code',
  title: id,
  prompt: 'The beginning',
  approvalPolicy: 'ask',
  state: 'working',
  lastSequence: minute,
  createdBy: 'phone',
  createdAt: at(0),
  updatedAt: at(minute),
  ...fields,
});

const project = (manager: AgentSession): AgentProject => ({
  id: 'shop',
  kind: 'repository',
  name: 'shop',
  manager,
  workers: { total: 0, atWork: 0 },
  others: { total: 0, atWork: 0 },
  computers: [],
  updatedAt: manager.updatedAt,
});

const pagesOf = (...pages: readonly (readonly AgentSession[])[]): Pages<AgentSession> => ({
  pages: pages.map((items, index) =>
    index < pages.length - 1 ? { items, nextCursor: `after ${index}` } : { items },
  ),
  pageParams: pages.map((_, index) => (index === 0 ? undefined : `after ${index - 1}`)),
});

const api = createApi({ hubUrl: 'http://hub.test' });
let queryClient: QueryClient;
beforeEach(() => {
  queryClient = new QueryClient();
});
afterEach(() => queryClient.clear());

const idsOf = (queryKey: readonly string[]) =>
  queryClient
    .getQueryData<Pages<AgentSession>>(queryKey)
    ?.pages.map(({ items }) => items.map(({ id }) => id));

test('numbers change the session everywhere, and nothing else of it', () => {
  const lead = session('lead', 5, { projectId: 'shop' });
  queryClient.setQueryData(agentKeys.session('lead'), { ...lead, prompt: 'All of it' });
  queryClient.setQueryData(agentKeys.runningSessions, [lead]);
  queryClient.setQueryData(agentKeys.recentSessions, pagesOf([session('new', 6), lead]));
  queryClient.setQueryData(agentKeys.projectList, [project(lead)]);
  queryClient.setQueryData(agentKeys.project('shop'), project(lead));

  const room = { used: 10, size: 100 };
  keepNumbers(queryClient, 'lead', { room, updatedAt: at(9), lastSequence: 9 });

  const changed = { ...lead, room, updatedAt: at(9), lastSequence: 9 };
  expect(queryClient.getQueryData(agentKeys.session('lead'))).toEqual({
    ...changed,
    prompt: 'All of it',
  });
  expect(queryClient.getQueryData(agentKeys.runningSessions)).toEqual([changed]);
  expect(idsOf(agentKeys.recentSessions)).toEqual([['lead', 'new']]);
  const changedProject = { ...project(changed), updatedAt: at(9) };
  expect(queryClient.getQueryData(agentKeys.projectList)).toEqual([changedProject]);
  expect(queryClient.getQueryData(agentKeys.project('shop'))).toEqual(changedProject);
});

test('numbers of a session that no list has change nothing', () => {
  const data = pagesOf([session('one', 1)]);
  queryClient.setQueryData(agentKeys.recentSessions, data);
  keepNumbers(queryClient, 'other', { lastSequence: 9 });
  expect(queryClient.getQueryData(agentKeys.recentSessions)).toBe(data);
});

test('a session goes to the lists that it belongs to now, and leaves the others', () => {
  const one = session('one', 1, { projectId: 'shop' });
  const lists = {
    recent: agentKeys.recentSessions,
    archived: agentKeys.archivedSessions,
    questions: agentKeys.questions,
    here: agentKeys.projectSessions('shop'),
    elsewhere: agentKeys.projectSessions('site'),
  };
  for (const key of Object.values(lists)) queryClient.setQueryData(key, pagesOf([]));
  queryClient.setQueryData(agentKeys.runningSessions, []);
  const where = () => [
    ...Object.entries(lists).flatMap(([name, key]) => (idsOf(key)?.flat().length ? [name] : [])),
    ...(queryClient.getQueryData<AgentSession[]>(agentKeys.runningSessions)?.length
      ? ['running']
      : []),
  ];

  keepSession({ api, queryClient }, one);
  expect(where()).toEqual(['recent', 'here', 'running']);
  keepSession({ api, queryClient }, { ...one, projectId: 'site', state: 'idle' });
  expect(where()).toEqual(['recent', 'elsewhere']);
  keepSession({ api, queryClient }, { ...one, state: 'idle', question: true });
  expect(where()).toEqual(['recent', 'questions', 'here']);
  keepSession({ api, queryClient }, { ...one, state: 'idle', archived: true });
  expect(where()).toEqual(['archived']);
});

test('a list stays in order: pinned first, then what changed last', () => {
  const pinned = session('pinned', 1, { pinned: true });
  queryClient.setQueryData(
    agentKeys.recentSessions,
    pagesOf([pinned, session('late', 8)], [session('early', 2)]),
  );
  keepSession({ api, queryClient }, session('early', 9));
  expect(idsOf(agentKeys.recentSessions)).toEqual([['pinned', 'early', 'late'], []]);
  keepSession({ api, queryClient }, session('middle', 5));
  expect(idsOf(agentKeys.recentSessions)).toEqual([['pinned', 'early', 'late'], ['middle']]);
});

test('what lies beyond the loaded pages is not put at their end', () => {
  const pages = pagesOf([session('late', 8)], []);
  queryClient.setQueryData(agentKeys.recentSessions, { ...pages, pages: pages.pages.slice(0, 1) });
  keepSession({ api, queryClient }, session('old', 1));
  expect(idsOf(agentKeys.recentSessions)).toEqual([['late']]);
});

test('a list whose page ended with the session has to be fetched again', () => {
  queryClient.setQueryData(
    agentKeys.recentSessions,
    pagesOf([session('late', 8), session('last', 7)], [session('early', 2)]),
  );
  expect(keepSession({ api, queryClient }, session('early', 3))).toEqual([]);
  expect(keepSession({ api, queryClient }, session('last', 9))).toEqual([agentKeys.recentSessions]);
});

test('an answer that came late does not bring back what was before', () => {
  const now = session('one', 8, { state: 'idle' });
  queryClient.setQueryData(agentKeys.session('one'), now);
  queryClient.setQueryData(agentKeys.recentSessions, pagesOf([now]));
  keepSession({ api, queryClient }, session('one', 5));
  expect(queryClient.getQueryData(agentKeys.session('one'))).toEqual(now);
  expect(queryClient.getQueryData(agentKeys.recentSessions)).toEqual(pagesOf([now]));
});

test('a list that is old already stays old', async () => {
  queryClient.setQueryData(agentKeys.recentSessions, pagesOf([session('one', 1)]));
  await queryClient.invalidateQueries({ queryKey: agentKeys.recentSessions });
  keepSession({ api, queryClient }, session('one', 5));
  expect(queryClient.getQueryState(agentKeys.recentSessions)?.isInvalidated).toBe(true);
});
