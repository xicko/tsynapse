import type { AgentSession } from '@tsynapse/api';
import { growthOfLetters, oneOff, Swap } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { View, XStack } from 'tamagui';

import { SendingLine } from '@/components/sending-line';
import { useContentSize } from '@/navigation/layout-store';

import { useOffer } from '../next-message/next-message-area';
import {
  ModelButton,
  PermissionButton,
  RoomButton,
  type Fullness,
} from '../steering/settings-buttons';

import { useQuietSize } from './quiet-size';

const roomForWords = oneOff(480, 'the permission, the model and the effort fit side by side');
const roomForWord = oneOff(350, 'one word for the permission fits beside the model');

function useFullness(): Fullness {
  const width = useContentSize().width / growthOfLetters();
  if (width >= roomForWords) return 'words';
  return width >= roomForWord ? 'word' : 'picture';
}

function EmptyPlace() {
  const offer = useOffer();
  const leadsToTheField =
    Platform.OS === 'web' ? ({ cursor: 'text', onPress: offer.focusField } as const) : {};
  return <View grow={1} self="stretch" {...leadsToTheField} />;
}

type MessageControlsProps = {
  readonly session: AgentSession;
  readonly isSlow: boolean;
  readonly attach: ReactNode;
  readonly children: ReactNode;
};

export function MessageControls({ session, isSlow, attach, children }: MessageControlsProps) {
  const fullness = useFullness();
  const { side } = useQuietSize();
  return (
    <XStack items="center" px="$2" pb="$2">
      {attach}
      <Swap at={isSlow ? 'sending' : 'settings'} style={{ flex: 1, minWidth: 0 }}>
        <XStack items="center" minH={side}>
          {isSlow ? (
            <SendingLine />
          ) : session.begunPolicy ? (
            <PermissionButton session={session} fullness={fullness} />
          ) : null}
          <EmptyPlace />
          {isSlow || !session.begunPolicy ? null : (
            <>
              <ModelButton session={session} fullness={fullness} />
              <RoomButton session={session} />
            </>
          )}
        </XStack>
      </Swap>
      {children}
    </XStack>
  );
}
