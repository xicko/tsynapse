import type { AgentSession, Api, HubEvent } from '@tsynapse/api';
import type { QueryClient, QueryKey } from '@tanstack/react-query';

import { hasFinished, hopOn } from '@/characters/gladness';
import { isInView, letRunningFetchesFinish, type QueryRefresher } from '@/events/query-refresher';
import { unwrap } from '@/hub/unwrap';
import type { Turns } from '@/queries/turns';

import { agentKeys } from '../keys';
import { isOpinion, isPinned } from '../overview/arrange-sessions';

import { currentCopies, keepNumbers, keepOpenSession, keepSession } from './kept-sessions';

type SessionNews = Extract<HubEvent, { type: 'agent.session.updated' }>['data'];

type NewsReader = {
  readonly api: Api;
  readonly queryClient: QueryClient;
  readonly refresher: QueryRefresher;
  readonly turns: Turns;
};

const rest = 2_000;
const restOfSayings = 15_000;
const restOfTokenUse = 60_000;

const countedByProjects = [
  agentKeys.projectList,
  agentKeys.hiddenProjects,
  agentKeys.openProjects,
  agentKeys.morning,
];

type Differs = (session: AgentSession, copy: AgentSession) => boolean;

const countsAnew: Differs = (session, copy) =>
  session.state !== copy.state ||
  session.continues !== copy.continues ||
  Boolean(session.archived) !== Boolean(copy.archived) ||
  isPinned(session) !== isPinned(copy) ||
  session.projectId !== copy.projectId ||
  session.role !== copy.role ||
  session.title !== copy.title ||
  session.suggestedTitle !== copy.suggestedTitle;

const usedMore: Differs = ({ tokens }, copy) =>
  tokens?.output !== copy.tokens?.output || tokens?.input !== copy.tokens?.input;

const wentOn: Differs = ({ lastSequence }, copy) => lastSequence !== copy.lastSequence;

export function createSessionNews({ api, queryClient, refresher, turns }: NewsReader) {
  const cache = queryClient.getQueryCache();
  const listsThatFailed = (): readonly QueryKey[] =>
    cache
      .findAll({ queryKey: agentKeys.sessions, type: 'active' })
      .filter(({ state }) => state.isInvalidated || state.status === 'error')
      .map(({ queryKey }) => queryKey);
  const isShown = (sessionId: string) =>
    [agentKeys.sessions, agentKeys.session(sessionId)].some(
      (queryKey) => cache.findAll({ queryKey, type: 'active' }).length > 0,
    );

  const readSayings = () => {
    refresher.refresh([agentKeys.projectList, agentKeys.openProjects], rest);
    return Promise.resolve();
  };

  async function read(sessionId: string, stale: readonly QueryKey[]) {
    if (!isInView() || !isShown(sessionId)) {
      refresher.refresh(stale);
      return;
    }
    const session = await unwrap(
      api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } } }),
    ).catch(() => undefined);
    if (!session) {
      refresher.refresh(stale);
      return;
    }
    refresher.refresh([agentKeys.waitingMessages(sessionId), agentKeys.opinions(sessionId)], rest);
    if (isOpinion(session)) {
      keepOpenSession({ api, queryClient }, session);
      return;
    }
    const copies = currentCopies(queryClient, sessionId);
    if (hasFinished(session, copies)) hopOn(session.nodeId);
    const isNews = (differs: Differs) =>
      copies.length === 0 || copies.some((copy) => differs(session, copy));
    refresher.refresh([...keepSession({ api, queryClient }, session), ...listsThatFailed()], rest);
    if (isNews(countsAnew)) refresher.refresh(countedByProjects, rest);
    else if (session.role === 'manager' && isNews(wentOn))
      turns.take('sayings', { work: readSayings, rest: restOfSayings });
    if (isNews(usedMore)) refresher.refresh([agentKeys.tokenUses], restOfTokenUse);
  }

  return ({ sessionId, numbers }: SessionNews, stale: readonly QueryKey[]) => {
    if (numbers) {
      refresher.refresh(keepNumbers(queryClient, sessionId, numbers), rest);
      if (numbers.tokens) refresher.refresh([agentKeys.tokenUses], restOfTokenUse);
      return;
    }
    turns.take(`session ${sessionId}`, {
      before: () => letRunningFetchesFinish(queryClient, agentKeys.sessions),
      work: () => read(sessionId, stale),
      rest,
    });
  };
}
