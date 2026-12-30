import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Eye, Hand, PenLine, ShieldCheck, ShieldOff, type X } from '@tamagui/lucide-icons';
import { Button, FadeIn, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { useQuietSize } from '../sessions/quiet-size';
import { isOffered, useSessionProvider } from '../use-providers';

import { percentOf } from './room';
import { RoomRing } from './room-ring';
import { openRoom } from './session-room-sheet';
import { openSettings } from './session-settings-sheet';
import { modelInShort, permissionOf, type Permission } from './settings';

const icons: Readonly<Record<Permission['kind'], typeof X>> = {
  ask: Hand,
  edit: PenLine,
  auto: ShieldCheck,
  read_only: Eye,
  everything: ShieldOff,
};

type SettingProps = {
  readonly session: AgentSession;
  readonly label: string;
  readonly words: string;
  readonly children: ReactNode;
};

function Setting({ session, label, words, children }: SettingProps) {
  const provider = useSessionProvider(session);
  const { side, reach } = useQuietSize();
  const inside = (
    <XStack items="center" gap="$1.5" shrink={1} minW={0}>
      {children}
    </XStack>
  );
  if (!isOffered(provider, 'settings')) {
    return (
      <View
        role="img"
        aria-label={words}
        height={side}
        px="$2"
        justify="center"
        shrink={1}
        minW={0}
      >
        {inside}
      </View>
    );
  }
  return (
    <Button
      look="ghost"
      height={side}
      minW={side}
      shrink={1}
      px="$2"
      {...reach}
      aria-label={label}
      onPress={() => openSettings(session)}
    >
      {inside}
    </Button>
  );
}

type WordsProps = { readonly color?: '$textFaint' | '$warningText'; readonly children: string };

function Words({ color = '$textFaint', children }: WordsProps) {
  return (
    <Text fontSize="$2" color={color} shrink={1} minW={0} numberOfLines={1}>
      {children}
    </Text>
  );
}

export type Fullness = 'words' | 'word' | 'picture';

type ButtonProps = { readonly session: AgentSession; readonly fullness: Fullness };

export function PermissionButton({ session, fullness }: ButtonProps) {
  const { kind, word, words, isUnusual } = permissionOf(session);
  const Icon = icons[kind];
  const color = isUnusual ? '$warningText' : '$textFaint';
  return (
    <Setting session={session} label={t`Change what it may do. ${words}`} words={words}>
      <Icon size="$icon.standard" color={color} shrink={0} />
      {fullness === 'picture' ? null : (
        <Words color={color}>{fullness === 'words' ? words : word}</Words>
      )}
    </Setting>
  );
}

export function ModelButton({ session, fullness }: ButtonProps) {
  const { model, words } = modelInShort(session, useSessionProvider(session));
  return (
    <Setting session={session} label={t`Change this session. ${words}`} words={words}>
      <Words>{fullness === 'words' ? words : model}</Words>
    </Setting>
  );
}

export function RoomButton({ session }: { readonly session: AgentSession }) {
  const provider = useSessionProvider(session);
  const { side, reach } = useQuietSize();
  const { room } = session;
  if (!room && !isOffered(provider, 'room')) return null;
  const percent = room ? percentOf(room) : 0;
  return (
    <FadeIn>
      <Button
        look="ghost"
        width={side}
        height={side}
        p={0}
        {...reach}
        aria-label={room ? t`${percent}% of the conversation is used` : t`Space and limits`}
        onPress={() => openRoom(session)}
      >
        <RoomRing percent={percent} />
      </Button>
    </FadeIn>
  );
}
