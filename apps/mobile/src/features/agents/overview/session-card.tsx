import type { AgentExcerpt, AgentSession } from '@tsynapse/api';
import { Pin } from '@tamagui/lucide-icons';
import { Badge } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { shortTime } from '@/time/format-time';

import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';
import { openSession } from '../open-agent';
import { modelOf } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { howFar } from '../tasks/task-words';
import { revealHidden } from '../text/plain-text';
import { useSessionProvider } from '../use-providers';

import { isPinned } from './arrange-sessions';

const promptPreview = 300;

type SessionCardProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly standstill: string | undefined;
  readonly news: boolean;
  readonly now: number;
  readonly shown?: boolean | undefined;
  readonly excerpt?: AgentExcerpt | undefined;
};

function ExcerptText({
  excerpt: { kind, before, match, after },
}: {
  readonly excerpt: AgentExcerpt;
}) {
  return (
    <Text fontSize="$2" color="$textMuted" numberOfLines={3}>
      {kind === 'prompt' ? 'You: ' : ''}
      {revealHidden(before)}
      <Text fontSize="$2" fontWeight="600" color="$color" bg="$infoSurface">
        {revealHidden(match)}
      </Text>
      {revealHidden(after)}
    </Text>
  );
}

export function SessionCard({
  session,
  computer,
  standstill,
  news,
  now,
  shown,
  excerpt,
}: SessionCardProps) {
  const { title, prompt, failure, updatedAt, tasks } = session;
  const model = modelOf(session, useSessionProvider(session));
  const place = [computer, folderName(session.directory), providerName(session.provider), model]
    .filter(Boolean)
    .join(' · ');
  const when = shortTime(updatedAt, now);
  const progress = tasks && howFar(tasks);
  const items = useSessionMenu(session, shown);
  const pinned = isPinned(session);
  const marks = [news && 'new', pinned && 'pinned', session.archived && 'archived'];
  return (
    <CardButton
      label={[title, stateLabel({ session, standstill, now }), progress, place, when, ...marks]
        .filter(Boolean)
        .join(', ')}
      shown={shown}
      menu={{ title: revealHidden(title), items }}
      onPress={() => openSession(session.id, excerpt?.sequence)}
    >
      <XStack justify="space-between" items="center" gap="$3">
        <SessionState session={session} standstill={standstill} now={now} />
        <XStack items="center" gap="$2" shrink={1}>
          {session.archived ? <Badge>Archived</Badge> : null}
          {news ? <Badge tone="accent">New</Badge> : null}
          {pinned ? <Pin size={14} color="$textMuted" /> : null}
          {progress ? (
            <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
              {progress}
            </Text>
          ) : null}
          <Text shrink={0} fontSize="$2" color="$textMuted">
            {when}
          </Text>
        </XStack>
      </XStack>
      <Text fontWeight="600" numberOfLines={2}>
        {revealHidden(title)}
      </Text>
      {excerpt ? (
        <ExcerptText excerpt={excerpt} />
      ) : (
        <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
          {revealHidden(prompt.slice(0, promptPreview).trim())}
        </Text>
      )}
      {failure && !session.continues ? (
        <Text fontSize="$2" color="$dangerText" numberOfLines={3}>
          {revealHidden(failure)}
        </Text>
      ) : null}
      <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
        {place}
      </Text>
    </CardButton>
  );
}
