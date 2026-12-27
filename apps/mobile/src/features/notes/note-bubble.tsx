import { faded, fullTarget, type MenuItem, menuTrigger, Reveal, Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { usePointedAt } from '@/components/use-pointed-at';

import { copyNote } from './note-menu';
import { isLong, shownLines } from './note-text';
import { NoteTextParts } from './note-text-parts';

const corner = '$5';
const tight = 6;
const onWeb = Platform.OS === 'web';

type NoteBubbleProps = {
  readonly body: string;
  readonly own: boolean;
  readonly sender: string;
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
    accessible: true,
    ...fullTarget,
    role: 'button',
    'aria-label': label,
    accessibilityHint: 'Copies the note',
    onPress: () => copyNote(body),
    pressStyle: { opacity: faded.pressed },
  };
}

export function NoteBubble({
  body,
  own,
  sender,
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
  return (
    <YStack px="$3" pt={startsRun ? '$3' : '$1'} items={side} gap="$1" {...watch}>
      {startsRun && !own ? (
        <Text px="$2" fontSize="$2" fontWeight="600" color="$textMuted" numberOfLines={1}>
          {sender}
        </Text>
      ) : null}
      <XStack
        maxW="88%"
        items="center"
        gap="$1"
        flexDirection={own ? 'row-reverse' : 'row'}
        minH="$true"
      >
        <YStack
          shrink={1}
          minH="$true"
          justify="center"
          px="$3.5"
          py="$2.5"
          rounded={corner}
          {...(endsRun ? { [near]: tight } : {})}
          bg={own ? '$accentSurface' : '$control'}
          {...pressable(`${own ? 'You' : sender}: ${body}`, body)}
          {...menuTrigger(own ? 'Your note' : `Note from ${sender}`, menu)}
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
          <XStack shrink={0} opacity={shown ? 1 : 0}>
            {tools}
          </XStack>
        ) : null}
      </XStack>
      {long ? (
        <XStack>
          <ShowMore open={open} onPress={() => setOpen(!open)} />
        </XStack>
      ) : null}
      <Reveal open={foot !== undefined} inGap="$1">
        <Text px="$2" fontSize="$1" color="$textMuted">
          {foot}
        </Text>
      </Reveal>
      {children ? <View px="$2">{children}</View> : null}
    </YStack>
  );
}
