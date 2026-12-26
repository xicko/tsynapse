import type { AgentApproval, AgentProject, AgentSession } from '@tsynapse/api';
import { useState } from 'react';

import { useHubMissing } from '@/events/connection-watch';
import { useHub } from '@/hub/hub-session';
import { loadMore } from '@/queries/load-more';

import { useWaitingApprovals } from '../approvals/approval-queries';
import { useStandstill } from '../use-standstill';

import { useProjects } from '../projects/project-queries';
import { projectOf } from '../projects/project-words';
import { useQuestions } from '../questions/question-queries';

import { arrangeProjects, type ArrangedProjects, type Reading } from './arrange-projects';
import { useRecentSessions, useRunningSessions } from './overview-queries';
import { hasNews, useSeenStore, type Seen } from './seen-store';
import { useLastingError } from './use-lasting-error';

export type Overview = ArrangedProjects & {
  readonly approvals: readonly AgentApproval[];
  readonly questions: readonly AgentSession[];
};

function useReading(
  shown: string | undefined,
  projects: readonly AgentProject[],
  seen: Seen | undefined,
): Reading | undefined {
  const [reading, setReading] = useState<Reading>();
  const session = projects.find(({ manager }) => manager?.id === shown)?.manager;
  if (reading?.sessionId === session?.id) return reading;
  const next = session && { sessionId: session.id, news: hasNews(session, seen) };
  setReading(next);
  return next;
}

export function useOverview(now: number, shown?: string) {
  const { hubUrl } = useHub();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const { standstillOf } = useStandstill();
  const approvals = useWaitingApprovals();
  const listed = useProjects();
  const isOlderHub = listed.data === null;
  const running = useRunningSessions(isOlderHub);
  const recent = useRecentSessions(isOlderHub);
  const questions = useQuestions(!isOlderHub);
  const sessions = isOlderHub ? [...(running.data ?? []), ...(recent.data ?? [])] : [];
  const projects = listed.data ?? sessions.map(projectOf);
  const reading = useReading(shown, projects, seen);
  const approvalsError = useLastingError(approvals);
  const projectsError = useLastingError(listed);
  const runningError = useLastingError(running);
  const recentError = useLastingError(recent);
  const questionsError = useLastingError(questions);

  const lists = isOlderHub ? [running, recent] : [listed, questions];
  const queries = [approvals, ...lists];
  const missing = useHubMissing();
  const settled =
    missing ||
    lists.every(({ data, errorUpdateCount }) => data !== undefined || errorUpdateCount > 0);
  const anyLoaded = queries.some(({ data }) => data !== undefined);
  const data: Overview | undefined =
    settled && anyLoaded
      ? {
          approvals: approvals.data ?? [],
          questions: isOlderHub ? [] : (questions.data ?? []),
          ...arrangeProjects(
            projects,
            seen,
            reading,
            (session) => standstillOf(session, now) !== undefined,
          ),
        }
      : undefined;
  const refetch = () => Promise.all(queries.map((query) => query.refetch()));
  const lastingError =
    approvalsError ??
    projectsError ??
    questionsError ??
    runningError ??
    (recent.isFetchNextPageError ? null : recentError);
  const currentError =
    approvals.error ?? listed.error ?? questions.error ?? running.error ?? recent.error;
  const query = {
    data,
    error: anyLoaded ? lastingError : currentError,
    dataUpdatedAt: isOlderHub ? recent.dataUpdatedAt : listed.dataUpdatedAt,
    refetch,
  };
  return { query, recent, loadNextPage: () => void loadMore(recent) };
}
