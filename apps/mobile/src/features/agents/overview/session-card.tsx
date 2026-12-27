import { t } from '@lingui/core/macro';
import type { AgentExcerpt, AgentSession } from '@tsynapse/api';
import { Pin } from '@tamagui/lucide-icons';
import { Badge, Name, Problem, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { ComputerMark } from '@/features/devices/computer-mark';
import { shortTime } from '@/time/format-time';

import { CardButton } from '../card-button';
import { providerName, workplaceName } from '../names';
import { openPressed } from '../open-agent';
import { modelOf } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { DragSession } from '../sides/drag-session';
import { howFar } from '../tasks/task-words';
import { revealHidden } from '../text/plain-text';
import { useSessionProvider } from '../use-providers';

import { isPinned } from './arrange-sessions';
import { ExcerptText } from './excerpt-text';
import { isAtWork } from './overview-queries';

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
      <CardButton
        label={[title, stateLabel({ session, standstill, now }), progress, place, when, ...marks]
          .filter(Boolean)
          .join(', ')}
        shown={shown}
        menu={{ title: revealHidden(title), items }}
        onPress={(event) => openPressed(event, session.id, excerpt?.sequence)}
      >
        <XStack items="center" gap="$3">
          <ComputerMark
            id={session.nodeId}
            isAtWork={isAtWork(session)}
            moves={isAtWork(session)}
          />
          <YStack flex={1} minW={0} gap="$2">
            <XStack justify="space-between" items="center" gap="$3">
              <SessionState session={session} standstill={standstill} now={now} />
              <XStack items="center" gap="$2" shrink={1}>
                {session.archived ? <Badge>{t`Archived`}</Badge> : null}
                {news ? <Badge tone="accent">{t`New`}</Badge> : null}
                {pinned ? <Pin size="$icon.small" color="$textMuted" /> : null}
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
            <Name fontSize="$3" fontWeight="600" lines={2}>
              {revealHidden(title)}
            </Name>
          </YStack>
        </XStack>
        {excerpt ? (
          <ExcerptText excerpt={excerpt} />
        ) : (
          <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
            {revealHidden(prompt.slice(0, promptPreview).trim())}
          </Text>
        )}
        {failure && !session.continues ? (
          <Problem numberOfLines={3} lasts>
            {revealHidden(failure)}
          </Problem>
        ) : null}
        <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
          {place}
        </Text>
      </CardButton>
    </DragSession>
  );
}
