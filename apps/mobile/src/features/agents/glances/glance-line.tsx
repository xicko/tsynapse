import { Button, FadeIn, growthOfLetters, oneOff, scale, Spoken, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';
import { useContentSize } from '@/navigation/layout-store';

import { useQuietSize } from '../sessions/quiet-size';

import type { Glance } from './glance';

type Name = Glance['name'];
type Length = 'words' | 'short' | 'count';

function textOf({ words, inShort = words, count, failed }: Glance, length: Length) {
  return { words, short: inShort, count: failed ? inShort : count }[length];
}

type GlanceButtonProps = {
  readonly glance: Glance;
  readonly isOpen: boolean;
  readonly length: Length;
  readonly onPress: () => void;
};

function GlanceButton({ glance, isOpen, length, onPress }: GlanceButtonProps) {
  const { side, reach } = useQuietSize();
  const { icon: Icon, words, busy = false } = glance;
  const shown = textOf(glance, length);
  const color = isOpen ? '$color' : '$textFaint';
  return (
    <Button
      look="ghost"
      height={side}
      minW={side}
      {...reach}
      maxW="100%"
      bg={isOpen ? '$control' : 'transparent'}
      px="$2"
      {...('opened' in glance ? { 'aria-expanded': isOpen } : {})}
      aria-label={words}
      busy={busy}
      onPress={onPress}
    >
      <XStack items="center" gap="$1.5" shrink={1} minW={0}>
        {busy ? null : <Icon size="$icon.small" color={color} shrink={0} />}
        {shown === undefined ? null : (
          <Text fontSize="$2" color={color} numberOfLines={1} shrink={1} minW={0}>
            {shown}
          </Text>
        )}
      </XStack>
    </Button>
  );
}

const besideWords = oneOff(38, 'the icon and the space around an entry');
const letter = oneOff(7.6, 'an average letter in the size of the line');

function widthOf(glances: readonly Glance[], length: Length): number {
  const growth = growthOfLetters();
  return glances.reduce(
    (width, glance) =>
      width + besideWords + (textOf(glance, length)?.toString().length ?? 0) * letter * growth,
    0,
  );
}

function longestIn(room: number, glances: readonly Glance[]): Length {
  const lengths: readonly Length[] = ['words', 'short'];
  return lengths.find((length) => widthOf(glances, length) <= room) ?? 'count';
}

type GlanceLineProps = {
  readonly glances: readonly Glance[];
  readonly open: Name | undefined;
  readonly onOpen: (name: Name | undefined) => void;
};

const givesWay = { flexShrink: 1, minWidth: scale.size[7] } as const;

export function GlanceLine({ glances, open, onOpen }: GlanceLineProps) {
  const { width } = useContentSize();
  const length = longestIn(width - 2 * pageEdge, glances);
  return (
    <XStack px="$1">
      {glances.map((glance) => (
        <FadeIn key={glance.name} style={givesWay}>
          <Spoken role="status">
            <GlanceButton
              glance={glance}
              isOpen={glance.name === open}
              length={length}
              onPress={() => {
                if ('onPress' in glance) glance.onPress();
                else onOpen(glance.name === open ? undefined : glance.name);
              }}
            />
          </Spoken>
        </FadeIn>
      ))}
    </XStack>
  );
}
