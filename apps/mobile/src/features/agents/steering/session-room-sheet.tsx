import type { AgentSession } from '@tsynapse/api';
import { Shrink } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Section } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { Meter } from '@/components/meter';
import { Failure } from '@/components/failure';
import { SheetScroll } from '@/components/sheet-scroll';
import { openSheet } from '@/sheets/open-sheet';
import { timeUntil } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { isInTurn } from '../live/in-turn';
import { useSendMessage, useSession } from '../sessions/session-queries';
import { revealHidden } from '../text/plain-text';
import { isOffered, useSessionProvider } from '../use-providers';

import { inThousands, percentOf } from './room';

const sheetId = 'session-room-sheet';
const makesRoom = '/compact';

type RoomRequest = { readonly session: AgentSession };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'session-room-sheet': SheetDefinition<{ payload: RoomRequest }>;
  }
}

export function openRoom(session: AgentSession) {
  void openSheet(sheetId, { session });
}

function Conversation({ session }: RoomRequest) {
  const { room } = session;
  if (!room) return <Text color="$textMuted">The agent tells it after its next answer.</Text>;
  return (
    <Meter
      name="Conversation"
      percent={percentOf(room)}
      note={`${inThousands(room.used)} of ${inThousands(room.size)} tokens`}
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
          ? 'You can make room when the agent is done with its turn.'
          : 'The agent sums up what was said so far and goes on from there. Details can get lost.'}
      </Text>
      <Failure what="Make room" error={message.error} />
      <Button
        icon={Shrink}
        busy={message.isPending}
        disabled={inTurn}
        onPress={() => message.mutate({ text: makesRoom, attachments: [], comments: [], key })}
      >
        Make room
      </Button>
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
      {isOffered(provider, 'room') ? <MakeRoom session={session} /> : null}
      {limits.length > 0 ? (
        <Section label="Your subscription">
          <YStack gap="$4">
            {limits.map(({ name, used, resetsAt }) => (
              <Meter
                key={name}
                name={revealHidden(name)}
                percent={used}
                note={
                  resetsAt ? `Starts again ${timeUntil(resetsAt, now)}` : 'Reset time not known'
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
    <BottomSheet id={sheetId} title="Room and limits">
      <SheetScroll>{payload ? <RoomAndLimits session={payload.session} /> : null}</SheetScroll>
    </BottomSheet>
  );
}
