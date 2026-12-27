import type { AgentProject, AgentSession, Api, SessionNumbers } from '@tsynapse/api';
import type { QueryClient, QueryFilters, QueryKey } from '@tanstack/react-query';

import { listedItems, withoutItem, type Pages } from '@/queries/pages';

import { agentKeys } from '../keys';
import { isPinned } from '../overview/arrange-sessions';

import { sessionOptions } from './session-options';

type Hub = { readonly api: Api; readonly queryClient: QueryClient };
type Change = (known: AgentSession | undefined) => AgentSession | undefined;
type SessionPages = Pages<AgentSession>;
type Projects = readonly AgentProject[];

const atWork: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

const pagedLists: readonly {
  readonly queryKey: QueryKey;
  readonly holds: (session: AgentSession, queryKey: QueryKey) => boolean;
}[] = [
  { queryKey: agentKeys.recentSessions, holds: ({ archived }) => !archived },
  { queryKey: agentKeys.archivedSessions, holds: ({ archived = false }) => archived },
  {
    queryKey: agentKeys.questions,
    holds: ({ archived, question }) => !archived && question === true,
  },
  {
    queryKey: agentKeys.sessionsOfProjects,
    holds: ({ archived, projectId }, queryKey) => !archived && queryKey.at(-1) === projectId,
  },
];

type Which = (queryKey: QueryKey, exact?: boolean) => QueryFilters;

const any: Which = (queryKey, exact = false) => ({ queryKey, exact });
const notOld: Which = (queryKey, exact = false) => ({
  queryKey,
  exact,
  predicate: ({ state }) => !state.isInvalidated,
});

function copiesOf(queryClient: QueryClient, id: string, which: Which): readonly AgentSession[] {
  const read = <Data>(queryKey: QueryKey, exact = false) =>
    queryClient.getQueriesData<Data>(which(queryKey, exact));
  const open = read<AgentSession>(agentKeys.session(id), true).flatMap(([, data]) => data ?? []);
  const running = read<readonly AgentSession[]>(agentKeys.runningSessions);
  const managers = read<Projects | null>(agentKeys.projectList)
    .flatMap(([, projects]) => projects ?? [])
    .flatMap(({ manager }) => manager ?? []);
  const listed = pagedLists.flatMap(({ queryKey }) => listedItems(read<SessionPages>(queryKey)));
  return [...open, ...running.flatMap(([, data]) => data ?? []), ...managers, ...listed].filter(
    (session) => session.id === id,
  );
}

export const knownSession = (queryClient: QueryClient, id: string): AgentSession | undefined =>
  copiesOf(queryClient, id, any)[0];

export const currentCopies = (queryClient: QueryClient, id: string): readonly AgentSession[] =>
  copiesOf(queryClient, id, notOld);

function write(queryClient: QueryClient, queryKey: QueryKey, data: unknown) {
  const updatedAt = queryClient.getQueryState(queryKey)?.dataUpdatedAt;
  queryClient.setQueryData(queryKey, data, updatedAt === undefined ? {} : { updatedAt });
}

const isBefore = (left: string, right: string) => Date.parse(left) < Date.parse(right);

function lastChangedFirst(left: AgentSession, right: AgentSession): number {
  return (
    Number(isPinned(right)) - Number(isPinned(left)) ||
    Date.parse(right.updatedAt) - Date.parse(left.updatedAt) ||
    (left.id < right.id ? 1 : -1)
  );
}

function withSession(list: SessionPages, session: AgentSession): SessionPages {
  const { pages } = list;
  const page = pages.findIndex(({ items }) =>
    items.some((item) => lastChangedFirst(session, item) < 0),
  );
  const isFurtherOn = page < 0 && pages.at(-1)?.nextCursor !== undefined;
  const place = page < 0 ? pages.length - 1 : page;
  return {
    ...list,
    pages: pages.map((one, index) =>
      index === place && !isFurtherOn
        ? { ...one, items: [...one.items, session].sort(lastChangedFirst) }
        : one,
    ),
  };
}

const endsAPage = ({ pages }: SessionPages, id: string) =>
  pages.some(({ items, nextCursor }) => nextCursor !== undefined && items.at(-1)?.id === id);

function changePagedLists(queryClient: QueryClient, id: string, change: Change) {
  const unsure: QueryKey[] = [];
  for (const { queryKey: lists, holds } of pagedLists) {
    for (const [queryKey, data] of queryClient.getQueriesData<SessionPages>(notOld(lists))) {
      if (!data) continue;
      const known = data.pages.flatMap(({ items }) => items).find((item) => item.id === id);
      const session = change(known);
      if (!session || session === known) continue;
      if (endsAPage(data, id)) unsure.push(queryKey);
      const others = withoutItem<AgentSession>(id)(data) ?? data;
      const isHeld = holds(session, queryKey);
      if (known || isHeld)
        write(queryClient, queryKey, isHeld ? withSession(others, session) : others);
    }
  }
  return unsure;
}

function changeRunning(queryClient: QueryClient, id: string, change: Change) {
  const lists = queryClient.getQueriesData<readonly AgentSession[]>(
    notOld(agentKeys.runningSessions),
  );
  for (const [queryKey, data] of lists) {
    const known = data?.find((item) => item.id === id);
    const session = change(known);
    if (!data || !session || session === known) continue;
    const isAtWork = atWork.has(session.state) && !session.archived;
    const others = data.filter((item) => item.id !== id);
    const inPlace = data.map((item) => (item.id === id ? session : item));
    if (isAtWork) write(queryClient, queryKey, known ? inPlace : [session, ...others]);
    else if (known) write(queryClient, queryKey, others);
  }
}

function changeManagers(queryClient: QueryClient, id: string, change: Change) {
  const inProject = (project: AgentProject): AgentProject => {
    const manager = project.manager?.id === id ? change(project.manager) : undefined;
    if (!manager || manager === project.manager) return project;
    const isLater = isBefore(project.updatedAt, manager.updatedAt);
    return { ...project, manager, updatedAt: isLater ? manager.updatedAt : project.updatedAt };
  };
  for (const queryKey of [agentKeys.projectList, agentKeys.hiddenProjects]) {
    const lists = queryClient.getQueriesData<Projects | null>(notOld(queryKey));
    for (const [, data] of lists) {
      const projects = data?.map(inProject);
      if (projects?.some((project, at) => project !== data?.[at])) {
        write(queryClient, queryKey, projects);
      }
    }
  }
  const open = queryClient.getQueriesData<AgentProject>(notOld(agentKeys.openProjects));
  for (const [queryKey, data] of open) {
    const project = data && inProject(data);
    if (project !== data) write(queryClient, queryKey, project);
  }
}

function changeLists(queryClient: QueryClient, id: string, change: Change): readonly QueryKey[] {
  changeRunning(queryClient, id, change);
  changeManagers(queryClient, id, change);
  return changePagedLists(queryClient, id, change);
}

export function keepOpenSession({ api, queryClient }: Hub, session: AgentSession): void {
  const { queryKey } = sessionOptions(api, session.id);
  if (!queryClient.getQueryState(queryKey)) return;
  queryClient.setQueryData(queryKey, (known) =>
    known && isBefore(session.updatedAt, known.updatedAt) ? known : session,
  );
}

export function keepSession(hub: Hub, session: AgentSession): readonly QueryKey[] {
  keepOpenSession(hub, session);
  return changeLists(hub.queryClient, session.id, (known) => {
    if (!known) return session;
    if (isBefore(session.updatedAt, known.updatedAt)) return known;
    return { ...session, prompt: known.prompt };
  });
}

export function keepNumbers(
  queryClient: QueryClient,
  id: string,
  { lastSequence = 0, updatedAt, room, tokens }: SessionNumbers,
): readonly QueryKey[] {
  const change: Change = (known) =>
    known && {
      ...known,
      lastSequence: Math.max(known.lastSequence, lastSequence),
      updatedAt: updatedAt && isBefore(known.updatedAt, updatedAt) ? updatedAt : known.updatedAt,
      ...(room ? { room } : {}),
      ...(tokens ? { tokens } : {}),
    };
  const open = queryClient.getQueriesData<AgentSession>(notOld(agentKeys.session(id), true));
  for (const [queryKey, data] of open) {
    if (data) write(queryClient, queryKey, change(data));
  }
  return changeLists(queryClient, id, change);
}
