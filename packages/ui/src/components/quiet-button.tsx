import type { X } from '@tamagui/lucide-icons';
import { View, XStack } from 'tamagui';

import { oneOff } from '../theme/one-off';

import { Button, inOneLineOrTwo, upToTwoLines, type ButtonProps } from './button';
import { ButtonWords } from './button-parts';
import { fromTheStart } from './pressable';
import { Swap } from './swap';
import { useForFingers, useTouched } from './touched';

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
  faint: '$textFaint',
  full: '$color',
  success: '$successText',
  danger: '$dangerText',
} as const;

const letters = {
  fingers: { fontSize: '$2', lineHeight: '$2' },
  mouse: {
    fontSize: oneOff(13, 'what is only beside a text is smaller than it'),
    lineHeight: '$2',
  },
} as const;

type CaptionProps = {
  readonly picture: Picture;
  readonly color: Color;
  readonly size: (typeof letters)[keyof typeof letters];
  readonly children: string;
};

function Caption({ picture: Shown, color, size, children }: CaptionProps) {
  return (
    <XStack items="center" gap="$1.5">
      <View shrink={0}>
        <Shown size="$icon.small" color={color} />
      </View>
      <ButtonWords shrink={1} {...size} color={color} {...inOneLineOrTwo()} {...fromTheStart}>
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
  const size = letters[useForFingers() ? 'fingers' : 'mouse'];
  const isLit = (isTouched || rest.forceStyle !== undefined) && !disabled;
  const color = isLit && tone === 'faint' ? colors.full : colors[tone];
  const shared = { ...rest, ...watches, look: 'quiet', disabled } as const;
  if (words === undefined) {
    const picture = <Picture size="$icon.standard" color={color} />;
    return <Button width="$true" px={0} {...shared} icon={picture} />;
  }
  if (others) {
    return (
      <Button {...shared}>
        <Steady picture={Picture} color={color} size={size} others={others} atEnd={atEnd}>
          {words}
        </Steady>
      </Button>
    );
  }
  return (
    <Button
      {...shared}
      color={color}
      fontSize={size.fontSize}
      icon={<Picture size="$icon.small" color={color} />}
      {...(long ? { textProps: { ...upToTwoLines, ...fromTheStart } } : {})}
    >
      {words}
    </Button>
  );
}
