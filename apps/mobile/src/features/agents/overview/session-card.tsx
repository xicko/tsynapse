import type { AgentExcerpt, AgentSession } from '@tsynapse/api';
import { Problem } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { ComputerMark } from '@/features/devices/computer-mark';
import { shortTime } from '@/time/format-time';

import { providerName, workplaceName } from '../names';
import { openPressed } from '../open-agent';
import { modelOf } from '../running-model';
import { isSaidInLists, SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { DragSession } from '../sides/drag-session';
import { SlimRow } from '../slim-row';
import { howFar } from '../tasks/task-words';
import { useSessionProvider } from '../use-providers';
import { sessionName } from '../session-name';

import { isPinned } from './arrange-sessions';
import { ExcerptText } from './excerpt-text';
import { isAtWork } from './overview-queries';

type SessionCardProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly standstill: string | undefined;
  readonly news: boolean;
  readonly now: number;
  readonly shown?: boolean | undefined;
  readonly excerpt?: AgentExcerpt | undefined;
};

export function SessionCard({
  session,
  computer,
  standstill,
  news,
  now,
  shown,
  excerpt,
}: SessionCardProps) {
  const { failure, updatedAt, tasks } = session;
  const hasFailed = failure !== undefined && !session.continues;
  const model = modelOf(session, useSessionProvider(session));
  const place = [computer, workplaceName(session), providerName(session.provider), model]
    .filter(Boolean)
    .join(' · ');
  const when = shortTime(updatedAt, now);
  const progress = tasks && howFar(tasks);
  const items = useSessionMenu(session, shown);
  const pinned = isPinned(session);
  const marks = [news && 'new', pinned && 'pinned', session.archived && 'archived'];
  return (
    <DragSession sessionId={session.id}>
      <SlimRow
        name={sessionName(session)}
        label={[
          sessionName(session),
          stateLabel({ session, standstill, now }),
          progress,
          place,
          when,
          ...marks,
        ]
          .filter(Boolean)
          .join(', ')}
        mark={
          <ComputerMark
            id={session.nodeId}
            isAtWork={isAtWork(session)}
            moves={isAtWork(session)}
          />
        }
        state={
          isSaidInLists({ session, standstill, now }) ? (
            <SessionState inHeader session={session} standstill={standstill} now={now} />
          ) : undefined
        }
        text={hasFailed ? '' : (standstill ?? place)}
        when={when}
        news={news}
        pinned={pinned}
        archived={session.archived}
        progress={progress}
        shown={shown}
        menu={items}
        below={
          <>
            {excerpt ? <ExcerptText excerpt={excerpt} /> : null}
            {hasFailed ? (
              <Problem numberOfLines={2} lasts>
                {revealHidden(failure)}
              </Problem>
            ) : null}
          </>
        }
        onPress={(event) => openPressed(event, session.id, excerpt?.sequence)}
      />
    </DragSession>
  );
}
