import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Badge, type MenuItem, Name, oneLineOrTwo, RowButton, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useHub } from '@/hub/hub-session';
import { useNow } from '@/time/use-now';
import { shortTime } from '@/time/format-time';

import { providerName } from '../names';
import { openPressed } from '../open-agent';
import { hasNews, useSeenStore } from '../overview/seen-store';
import { isRunning } from '../overview/arrange-sessions';
import { SessionState, stateLabel } from '../session-state';
import { useSessionMenu } from '../sessions/use-session-menu';
import { DragSession } from '../sides/drag-session';
import { tokensShown } from '../tokens/token-words';
import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';

type ProjectSessionRowProps = {
  readonly session: AgentSession;
  readonly namesProgram: boolean;
  readonly shown?: boolean | undefined;
};

type SessionLineProps = ProjectSessionRowProps & { readonly actions?: readonly MenuItem[] };

export function SessionLine({ session, namesProgram, shown, actions = [] }: SessionLineProps) {
  const { hubUrl } = useHub();
  const now = useNow();
  const computers = useComputers();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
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
    <DragSession sessionId={session.id}>
      <RowButton
        title={title}
        label={label.filter(Boolean).join(', ')}
        shown={shown}
        actions={actions}
        onPress={(event) => openPressed(event, session.id)}
      >
        <YStack flex={1} minW={0} gap="$1">
          <XStack items="center" gap="$3">
            <View flex={1} minW={0}>
              <Name text="left" fontSize="$3" fontWeight="500" color="$color" lines={1}>
                {title}
              </Name>
            </View>
            {isNew ? <Badge tone="accent">{t`New`}</Badge> : null}
            <Text shrink={0} fontSize="$2" color="$textMuted">
              {when}
            </Text>
          </XStack>
          <XStack items="center" gap="$3">
            <View shrink={0} maxW="50%">
              <SessionState session={session} standstill={standstill} now={now} />
            </View>
            <XStack grow={1} shrink={1} flexBasis="auto" minW={0} justify="flex-end" gap="$1">
              <Text
                shrink={1}
                minW={0}
                fontSize="$2"
                color="$textMuted"
                numberOfLines={oneLineOrTwo()}
              >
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
    </DragSession>
  );
}

export function ProjectSessionRow(props: ProjectSessionRowProps) {
  return <SessionLine {...props} actions={useSessionMenu(props.session)} />;
}
