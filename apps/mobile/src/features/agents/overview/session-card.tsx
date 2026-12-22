import type { AgentSession } from '@tsynapse/api';
import { router } from 'expo-router';
import { Text, XStack } from 'tamagui';

import { sessionHref } from '../agent-routes';
import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';
import { SessionState, stateLabel } from '../session-state';
import { revealHidden } from '../text/plain-text';
import { timeAgo } from '../time';

const promptPreview = 300;

type SessionCardProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly news: boolean;
  readonly now: number;
};

export function SessionCard({ session, computer, news, now }: SessionCardProps) {
  const { title, state, prompt, failure, updatedAt } = session;
  const place = [computer, folderName(session.directory), providerName(session.provider)].join(
    ' · ',
  );
  const when = timeAgo(updatedAt, now);
  return (
    <CardButton
      label={[title, stateLabel(state), place, when, news ? 'new' : ''].filter(Boolean).join(', ')}
      onPress={() => router.push(sessionHref(session.id))}
    >
      <XStack justify="space-between" items="center" gap="$3">
        <SessionState state={state} />
        <XStack items="center" gap="$2" shrink={1}>
          {news ? (
            <Text fontSize="$1" fontWeight="600" color="$white" bg="$blue8" px="$2" rounded="$3">
              New
            </Text>
          ) : null}
          <Text fontSize="$2" color="$color9">
            {when}
          </Text>
        </XStack>
      </XStack>
      <Text fontWeight="600" numberOfLines={2}>
        {revealHidden(title)}
      </Text>
      <Text fontSize="$2" color="$color10" numberOfLines={2}>
        {revealHidden(prompt.slice(0, promptPreview).trim())}
      </Text>
      {failure ? (
        <Text fontSize="$2" color="$red10" numberOfLines={3}>
          {revealHidden(failure)}
        </Text>
      ) : null}
      <Text fontSize="$2" color="$color9" numberOfLines={1}>
        {place}
      </Text>
    </CardButton>
  );
}
