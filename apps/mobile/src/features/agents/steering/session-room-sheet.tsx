import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Shrink } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Section, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { Meter } from '@/components/meter';
import { Failure } from '@/components/failure';
import { openSheet } from '@/sheets/open-sheet';
import { timeUntil } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { limitName } from '../accounts/limit-words';
import { isInTurn } from '../live/in-turn';
import { useSendMessage, useSession } from '../sessions/session-queries';
import { isOffered, useSessionProvider } from '../use-providers';

import { inThousands, percentOf } from './room';
import { RoomParts } from './room-parts';

const sheetId = 'session-room-sheet';
const makesRoom = '/compact';

type RoomRequest = { readonly session: AgentSession };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'session-room-sheet': SheetDefinition<{ payload: RoomRequest }>;
  }
}

export function openRoom(session: AgentSession) {
  void openSheet(sheetId, { session });
}

function Conversation({ session }: RoomRequest) {
  const { room } = session;
  if (!room)
    return <Text color="$textMuted">{t`The agent reports it after its next answer.`}</Text>;
  return (
    <Meter
      name={t`Conversation`}
      percent={percentOf(room)}
      note={t`${{ used: inThousands(room.used) }} of ${{ size: inThousands(room.size) }} tokens`}
    />
  );
}

function MakeRoom({ session }: RoomRequest) {
  const message = useSendMessage(session.id, () => void SheetManager.hide(sheetId));
  const inTurn = isInTurn(session);
  const key = `room-${session.id}-${session.lastSequence}`;
  return (
    <YStack gap="$3">
      <Text fontSize="$2" color="$textMuted">
        {inTurn
          ? t`The agent has to finish its turn first.`
          : t`The agent sums up the conversation. Details can get lost.`}
      </Text>
      <Failure what={t`Make space`} error={message.error} />
      <Button
        icon={Shrink}
        busy={message.isPending}
        disabled={inTurn}
        onPress={() => message.mutate({ text: makesRoom, attachments: [], comments: [], key })}
      >{t`Make space`}</Button>
    </YStack>
  );
}

function RoomAndLimits({ session: opened }: RoomRequest) {
  const { data: session = opened } = useSession(opened.id);
  const provider = useSessionProvider(session, 0);
  const now = useNow();
  const { limits = [] } = provider ?? {};
  return (
    <YStack gap="$5">
      <Conversation session={session} />
      <RoomParts sessionId={session.id} />
      {isOffered(provider, 'room') ? <MakeRoom session={session} /> : null}
      {limits.length > 0 ? (
        <Section label={t`Your subscription`}>
          <YStack gap="$4">
            {limits.map(({ name, used, resetsAt, windowMinutes }) => (
              <Meter
                key={name}
                name={limitName({ name, windowMinutes })}
                percent={used}
                note={
                  resetsAt
                    ? t`Starts again ${{ time: timeUntil(resetsAt, now) }}`
                    : t`Reset time not known`
                }
              />
            ))}
          </YStack>
        </Section>
      ) : null}
    </YStack>
  );
}

export function SessionRoomSheet({ payload }: SheetProps<'session-room-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Space and limits`}>
      {payload ? <RoomAndLimits session={payload.session} /> : null}
    </BottomSheet>
  );
}
