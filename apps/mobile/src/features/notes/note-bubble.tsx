import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import {
  faded,
  fullTarget,
  type MenuItem,
  menuTrigger,
  reachable,
  Reveal,
  scale,
  Text,
} from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { usePointedAt } from '@/components/use-pointed-at';

import { copyNote } from './note-menu';
import { isLong, shownLines } from './note-text';
import { NoteTextParts } from './note-text-parts';
import { besideGap, type RoomBeside } from './room-beside';
import { SenderFace, SenderName } from './sender-parts';

const corner = '$5';
const tight = 6;
const onWeb = Platform.OS === 'web';

type NoteBubbleProps = {
  readonly body: string;
  readonly own: boolean;
  readonly sender: string;
  readonly device?: Device | undefined;
  readonly room: RoomBeside;
  readonly startsRun: boolean;
  readonly endsRun: boolean;
  readonly foot?: string | undefined;
  readonly menu: readonly MenuItem[];
  readonly tools?: ReactNode;
  readonly children?: ReactNode;
};

function pressable(label: string, body: string): object {
  if (onWeb) return {};
  return {
    ...reachable,
    ...fullTarget,
    role: 'button',
    'aria-label': label,
    accessibilityHint: t`Copies the message`,
    onPress: () => copyNote(body),
    pressStyle: { opacity: faded.pressed },
  };
}

export function NoteBubble({
  body,
  own,
  sender,
  device,
  room,
  startsRun,
  endsRun,
  foot,
  menu,
  tools,
  children,
}: NoteBubbleProps) {
  const [open, setOpen] = useState(false);
  const { shown, watch } = usePointedAt();
  const long = isLong(body);
  const side = own ? 'flex-end' : 'flex-start';
  const near = own ? 'borderBottomRightRadius' : 'borderBottomLeftRadius';
  const beside = own ? 0 : room.face + besideGap;
  const from = own ? t`Your message` : t`Message from ${sender}`;
  return (
    <YStack
      px={room.edge}
      pt={startsRun ? '$3' : '$1'}
      items={side}
      gap="$1"
      {...(onWeb ? { role: 'group', 'aria-label': from } : {})}
      {...watch}
    >
      {startsRun && !own ? (
        <View pl={beside} maxW="100%">
          <SenderName name={sender} device={device} />
        </View>
      ) : null}
      <XStack width="100%" items="center" flexDirection={own ? 'row-reverse' : 'row'} minH="$true">
        {own ? null : <SenderFace device={device} size={room.face} shown={endsRun} />}
        <YStack
          shrink={0}
          maxW={own ? room.widestOwn : room.widest}
          minH="$true"
          justify="center"
          px="$3.5"
          py="$2.5"
          rounded={corner}
          {...(endsRun ? { [near]: tight } : {})}
          bg={own ? '$accentSurface' : '$control'}
          {...pressable(own ? t`You: ${body}` : `${sender}: ${body}`, body)}
          {...menuTrigger(from, menu)}
        >
          <Text
            fontSize="$3"
            {...(onWeb ? { select: 'text' } : {})}
            numberOfLines={long && !open ? shownLines : undefined}
          >
            <NoteTextParts body={body} />
          </Text>
        </YStack>
        {onWeb && tools ? (
          <XStack
            shrink={1}
            self="flex-end"
            justify={own ? 'flex-start' : 'flex-end'}
            opacity={shown ? 1 : 0}
            pointerEvents={shown ? 'auto' : 'none'}
          >
            <XStack shrink={0} rounded={corner} bg="$surface">
              {tools}
            </XStack>
          </XStack>
        ) : null}
      </XStack>
      {long ? (
        <XStack pl={beside}>
          <ShowMore open={open} onPress={() => setOpen(!open)} />
        </XStack>
      ) : null}
      <Reveal open={foot !== undefined} inGap="$1">
        <Text pl={beside + scale.space[2]} pr="$2" fontSize="$1" color="$textMuted">
          {foot}
        </Text>
      </Reveal>
      {children ? <View px="$2">{children}</View> : null}
    </YStack>
  );
}
