import type { AgentSession } from '@tsynapse/api';
import { Badge } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { shortTime } from '@/time/format-time';

import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';
import { openSession } from '../open-agent';
import { modelOf } from '../running-model';
import { SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-removal';
import { revealHidden } from '../text/plain-text';
import { useSessionProvider } from '../use-providers';

const promptPreview = 300;

type SessionCardProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly standstill: string | undefined;
  readonly news: boolean;
  readonly now: number;
  readonly shown?: boolean | undefined;
};

export function SessionCard({ session, computer, standstill, news, now, shown }: SessionCardProps) {
  const { title, prompt, failure, updatedAt } = session;
  const model = modelOf(session, useSessionProvider(session));
  const place = [computer, folderName(session.directory), providerName(session.provider), model]
    .filter(Boolean)
    .join(' · ');
  const when = shortTime(updatedAt, now);
  const items = useSessionMenu(session, shown);
  return (
    <CardButton
      label={[title, stateLabel({ session, standstill, now }), place, when, news ? 'new' : '']
        .filter(Boolean)
        .join(', ')}
      shown={shown}
      menu={{ title: revealHidden(title), items }}
      onPress={() => openSession(session.id)}
    >
      <XStack justify="space-between" items="center" gap="$3">
        <SessionState session={session} standstill={standstill} now={now} />
        <XStack items="center" gap="$2" shrink={1}>
          {news ? <Badge tone="accent">New</Badge> : null}
          <Text fontSize="$2" color="$textMuted">
            {when}
          </Text>
        </XStack>
      </XStack>
      <Text fontWeight="600" numberOfLines={2}>
        {revealHidden(title)}
      </Text>
      <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
        {revealHidden(prompt.slice(0, promptPreview).trim())}
      </Text>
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
