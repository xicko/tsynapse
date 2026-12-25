import type { AgentExcerpt, AgentSession } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { useNow } from '@/time/use-now';

import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';

import { hasNews, useSeenStore } from './seen-store';
import { SessionCard } from './session-card';

const minute = 60_000;

type ListedSessionProps = {
  readonly session: AgentSession;
  readonly shown: boolean | undefined;
  readonly excerpt?: AgentExcerpt | undefined;
};

export function ListedSession({ session, shown, excerpt }: ListedSessionProps) {
  const { hubUrl } = useHub();
  const now = useNow(minute);
  const computers = useComputers();
  const { standstillOf } = useStandstill();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  return (
    <SessionCard
      session={session}
      computer={computers.nameOf(session.nodeId)}
      standstill={standstillOf(session, now)}
      news={hasNews(session, seen)}
      now={now}
      shown={shown}
      excerpt={excerpt}
    />
  );
}
