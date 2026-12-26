import type { AgentSession } from '@tsynapse/api';
import { Badge, RowButton } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { useNow } from '@/time/use-now';
import { shortTime } from '@/time/format-time';

import { providerName } from '../names';
import { openSession } from '../open-agent';
import { hasNews, useSeenStore } from '../overview/seen-store';
import { isRunning } from '../overview/arrange-sessions';
import { SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { revealHidden } from '../text/plain-text';
import { tokensShown } from '../tokens/token-words';
import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';

type ProjectSessionRowProps = {
  readonly session: AgentSession;
  readonly namesProgram: boolean;
  readonly shown?: boolean | undefined;
};

export function ProjectSessionRow({ session, namesProgram, shown }: ProjectSessionRowProps) {
  const { hubUrl } = useHub();
  const now = useNow();
  const computers = useComputers();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const items = useSessionMenu(session);
  const { standstillOf } = useStandstill();
  const standstill = standstillOf(session, now);
  const title = revealHidden(session.title);
  const place = [computers.nameOf(session.nodeId), namesProgram && providerName(session.provider)]
    .filter(Boolean)
    .join(' · ');
  const tokens = session.tokens && tokensShown(session.tokens);
  const when = shortTime(session.updatedAt, now);
  const isNew = session.role !== 'worker' && !isRunning(session) && hasNews(session, seen);
  const label = [
    title,
    stateLabel({ session, standstill, now }),
    place,
    tokens,
    when,
    isNew && 'new',
  ];
  return (
    <RowButton
      title={title}
      label={label.filter(Boolean).join(', ')}
      shown={shown}
      actions={items}
      onPress={() => openSession(session.id)}
    >
      <YStack flex={1} minW={0} gap="$1">
        <XStack items="center" gap="$3">
          <Text
            flex={1}
            minW={0}
            text="left"
            fontSize="$3"
            fontWeight="500"
            color="$color"
            numberOfLines={1}
          >
            {title}
          </Text>
          {isNew ? <Badge tone="accent">New</Badge> : null}
          <Text shrink={0} fontSize="$2" color="$textMuted">
            {when}
          </Text>
        </XStack>
        <XStack items="center" gap="$3">
          <SessionState session={session} standstill={standstill} now={now} />
          <XStack grow={1} shrink={1} flexBasis="auto" minW={0} justify="flex-end" gap="$1">
            <Text shrink={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
              {place}
            </Text>
            {tokens ? (
              <Text shrink={0} fontSize="$2" color="$textMuted">
                {`· ${tokens}`}
              </Text>
            ) : null}
          </XStack>
        </XStack>
      </YStack>
    </RowButton>
  );
}
