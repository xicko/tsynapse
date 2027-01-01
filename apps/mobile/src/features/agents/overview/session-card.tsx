import type { AgentExcerpt, AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
import { shortTime } from '@/time/format-time';

import { providerName, workplaceName } from '../names';
import { openPressed } from '../open-agent';
import { modelOf } from '../running-model';
import { stateOf } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { DragSession } from '../sides/drag-session';
import { SlimRow } from '../slim-row';
import { howFar } from '../tasks/task-words';
import { useSessionProvider } from '../use-providers';
import { sessionName } from '../session-name';

import { isPinned } from './arrange-sessions';
import { ExcerptText } from './excerpt-text';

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
  const state = stateOf({ session, standstill, now });
  const problem = failure !== undefined && !session.continues && revealHidden(failure);
  const doing = problem || standstill;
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
        label={[sessionName(session), state.label, problem, progress, place, when, ...marks]
          .filter(Boolean)
          .join(', ')}
        state={state}
        text={doing ? `${computer} · ${doing}` : place}
        when={when}
        news={news}
        pinned={pinned}
        archived={session.archived}
        progress={progress}
        shown={shown}
        menu={items}
        below={excerpt ? <ExcerptText excerpt={excerpt} /> : undefined}
        onPress={(event) => openPressed(event, session.id, excerpt?.sequence)}
      />
    </DragSession>
  );
}
