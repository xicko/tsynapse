import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, FadeIn, oneLineOrTwo, Text } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import { View, XStack } from 'tamagui';

import { isOffered, useSessionProvider } from '../use-providers';

import { percentOf } from './room';
import { RoomRing } from './room-ring';
import { openRoom } from './session-room-sheet';
import { openSettings } from './session-settings-sheet';
import { inShort } from './settings';

const roomForThePercent = 400;
const small = { fontSize: '$2', color: '$textMuted' } as const;

function RoomButton({ session }: { readonly session: AgentSession }) {
  const { room } = session;
  const { width } = useWindowDimensions();
  const percent = room ? percentOf(room) : 0;
  const label = room ? t`${percent}% of the conversation is used` : t`Room and limits`;
  return (
    <FadeIn>
      <Button
        look="ghost"
        height="$true"
        minW="$true"
        px="$2"
        aria-label={label}
        onPress={() => openRoom(session)}
      >
        <XStack items="center" gap="$2">
          {room && width >= roomForThePercent ? (
            <Text {...small} fontVariant={['tabular-nums']}>{`${percent}%`}</Text>
          ) : null}
          <RoomRing percent={percent} />
        </XStack>
      </Button>
    </FadeIn>
  );
}

export function SettingsLine({ session }: { readonly session: AgentSession }) {
  const provider = useSessionProvider(session);
  if (!session.begunPolicy) return null;
  const words = inShort(session, provider);
  const text = (
    <Text {...small} shrink={1} minW={0} text="left" numberOfLines={oneLineOrTwo()}>
      {words}
    </Text>
  );
  return (
    <XStack items="center" justify="space-between" gap="$1" ml="$-2">
      {isOffered(provider, 'settings') ? (
        <Button
          look="ghost"
          height="auto"
          minH="$true"
          shrink={1}
          minW={0}
          px="$2"
          aria-label={t`Change this session. ${words}`}
          onPress={() => openSettings(session)}
        >
          <XStack items="center" gap="$1" shrink={1} minW={0}>
            {text}
            <FadeIn>
              <ChevronDown size="$icon.small" color="$textMuted" />
            </FadeIn>
          </XStack>
        </Button>
      ) : (
        <View minH="$true" px="$2" justify="center" shrink={1} minW={0}>
          {text}
        </View>
      )}
      {session.room || isOffered(provider, 'room') ? <RoomButton session={session} /> : null}
    </XStack>
  );
}
