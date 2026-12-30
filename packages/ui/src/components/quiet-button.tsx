import type { X } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { View, XStack } from 'tamagui';

import { oneOff } from '../theme/one-off';
import type { QuietSizes } from '../theme/quiet-sizes';

import { Button, inOneLineOrTwo, upToTwoLines, type ButtonProps } from './button';
import { ButtonWords } from './button-parts';
import { fromTheStart } from './pressable';
import { Swap } from './swap';
import { useQuietSizes, useTouched } from './touched';

type Picture = typeof X;
type Color = (typeof colors)[Tone];
type Tone = 'faint' | 'full' | 'success' | 'danger';

export type QuietButtonProps = Omit<
  ButtonProps,
  'look' | 'children' | 'color' | 'icon' | 'iconAfter' | 'size' | 'fontSize' | 'textProps'
> & {
  readonly icon: Picture;
  readonly children?: string;
  readonly others?: readonly string[];
  readonly tone?: Tone;
  readonly long?: boolean;
  readonly atEnd?: boolean;
};

const colors = {
  faint: '$textQuiet',
  full: '$color',
  success: '$successText',
  danger: '$dangerText',
} as const;

const calm = '400';

function reachOf({ height, around, round }: QuietSizes): object {
  if (Platform.OS !== 'web') return { minH: height, rounded: round, hitSlop: around };
  const corner = oneOff(
    `${round}px ${round + around}px`,
    'the edge that nobody sees takes its height away from the corner inside of it',
  );
  return {
    minH: height + 2 * around,
    my: -around,
    borderTopWidth: around,
    borderBottomWidth: around,
    borderTopLeftRadius: corner,
    borderTopRightRadius: corner,
    borderBottomLeftRadius: corner,
    borderBottomRightRadius: corner,
    backgroundClip: 'padding-box',
  };
}

type CaptionProps = {
  readonly picture: Picture;
  readonly color: Color;
  readonly sizes: QuietSizes;
  readonly children: string;
};

function Caption({ picture: Shown, color, sizes, children }: CaptionProps) {
  return (
    <XStack items="center" gap="$1.5">
      <View shrink={0}>
        <Shown size={sizes.icon} color={color} />
      </View>
      <ButtonWords
        shrink={1}
        fontSize={sizes.letters}
        lineHeight="$2"
        fontWeight={calm}
        color={color}
        {...inOneLineOrTwo()}
        {...fromTheStart}
      >
        {children}
      </ButtonWords>
    </XStack>
  );
}

type SteadyProps = CaptionProps & { readonly others: readonly string[]; readonly atEnd: boolean };

function Steady({ others, atEnd, children, ...look }: SteadyProps) {
  return (
    <View shrink={1} minW={0} items={atEnd ? 'flex-end' : 'flex-start'}>
      <Swap at={children}>
        <Caption {...look}>{children}</Caption>
      </Swap>
      {others
        .filter((other) => other !== children)
        .map((other) => (
          <View key={other} aria-hidden height={0} opacity={0} overflow="hidden">
            <Caption {...look}>{other}</Caption>
          </View>
        ))}
    </View>
  );
}

export function QuietButton({
  icon: Picture,
  children: words,
  others,
  tone = 'faint',
  long = false,
  atEnd = false,
  disabled = false,
  ...rest
}: QuietButtonProps) {
  const { isTouched, watches } = useTouched(words !== undefined);
  const sizes = useQuietSizes();
  const isLit = (isTouched || rest.forceStyle !== undefined) && !disabled;
  const color = isLit && tone === 'faint' ? colors.full : colors[tone];
  const shared = {
    ...reachOf(sizes),
    ...rest,
    ...watches,
    look: 'quiet',
    disabled,
    fontWeight: calm,
  } as const;
  if (words === undefined) {
    const picture = <Picture size={sizes.icon} color={color} />;
    return <Button width="$true" px={0} {...shared} icon={picture} />;
  }
  if (others) {
    return (
      <Button {...shared}>
        <Steady picture={Picture} color={color} sizes={sizes} others={others} atEnd={atEnd}>
          {words}
        </Steady>
      </Button>
    );
  }
  return (
    <Button
      {...shared}
      color={color}
      fontSize={sizes.letters}
      icon={<Picture size={sizes.icon} color={color} />}
      {...(long ? { textProps: { ...upToTwoLines, ...fromTheStart } } : {})}
    >
      {words}
    </Button>
  );
}
