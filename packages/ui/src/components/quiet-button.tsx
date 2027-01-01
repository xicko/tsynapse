import type { X } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { View, XStack, type ColorTokens } from 'tamagui';

import { oneOff } from '../theme/one-off';
import type { QuietSizes } from '../theme/quiet-sizes';

import { Button, inOneLineOrTwo, upToTwoLines, type ButtonProps } from './button';
import { ButtonWords } from './button-parts';
import { fromTheStart } from './pressable';
import { Swap } from './swap';
import { useQuietSizes, useTouched } from './touched';

type Picture = typeof X;
type Tone = 'plain' | 'success' | 'danger';
type Colors = { readonly words: ColorTokens; readonly picture: ColorTokens };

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

const atRest = {
  plain: { words: '$color', picture: '$textQuiet' },
  success: { words: '$successText', picture: '$successText' },
  danger: { words: '$dangerText', picture: '$dangerText' },
} as const;

const colorsOf = (tone: Tone, isLit: boolean): Colors =>
  isLit ? { ...atRest[tone], picture: atRest[tone].words } : atRest[tone];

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
  readonly colors: Colors;
  readonly sizes: QuietSizes;
  readonly children: string;
};

function Caption({ picture: Shown, colors, sizes, children }: CaptionProps) {
  return (
    <XStack items="center" gap="$1.5">
      <View shrink={0}>
        <Shown size={sizes.icon} color={colors.picture} />
      </View>
      <ButtonWords
        shrink={1}
        fontSize={sizes.letters}
        lineHeight="$2"
        color={colors.words}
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
  tone = 'plain',
  long = false,
  atEnd = false,
  disabled = false,
  ...rest
}: QuietButtonProps) {
  const { isTouched, watches } = useTouched(words !== undefined);
  const sizes = useQuietSizes();
  const isLit = (isTouched || rest.forceStyle !== undefined) && !disabled;
  const colors = colorsOf(tone, isLit);
  const shared = {
    ...reachOf(sizes),
    ...rest,
    ...watches,
    look: 'quiet',
    disabled,
  } as const;
  if (words === undefined) {
    const picture = <Picture size={sizes.icon} color={colors.picture} />;
    return <Button width="$true" px={0} {...shared} icon={picture} />;
  }
  if (others) {
    return (
      <Button {...shared}>
        <Steady picture={Picture} colors={colors} sizes={sizes} others={others} atEnd={atEnd}>
          {words}
        </Steady>
      </Button>
    );
  }
  return (
    <Button
      {...shared}
      color={colors.words}
      fontSize={sizes.letters}
      icon={<Picture size={sizes.icon} color={colors.picture} />}
      {...(long ? { textProps: { ...upToTwoLines, ...fromTheStart } } : {})}
    >
      {words}
    </Button>
  );
}
