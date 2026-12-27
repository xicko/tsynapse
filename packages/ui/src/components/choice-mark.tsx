import { Check, Minus } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Spinner, View } from 'tamagui';

import { oneOff } from '../theme/one-off';

import { FadeIn } from './fade-in';
import { shortWait } from './pressable';

export const markSize = '$5';
const thick = oneOff(3, 'a thin check is hard to see in a small box');

type FrameProps = {
  readonly round: boolean;
  readonly filled: boolean;
  readonly on: boolean;
  readonly busy: boolean;
  readonly children: ReactNode;
};

function MarkFrame({ round, filled, on, busy, children }: FrameProps) {
  return (
    <View
      aria-hidden
      animation="quick"
      animateOnly={['backgroundColor', 'borderColor']}
      width={markSize}
      height={markSize}
      shrink={0}
      items="center"
      justify="center"
      rounded={round ? '$round' : '$2'}
      borderWidth={busy ? 0 : '$line.strong'}
      borderColor={on ? '$accent' : '$borderStrong'}
      bg={filled && on && !busy ? '$accent' : 'transparent'}
    >
      {busy ? (
        <FadeIn after={shortWait}>
          <Spinner size="small" color="$accentText" />
        </FadeIn>
      ) : (
        children
      )}
    </View>
  );
}

type AppearsProps = { readonly on: boolean; readonly children?: ReactNode };

function Appears({ on, children }: AppearsProps) {
  return (
    <View
      animation="quick"
      animateOnly={['opacity', 'transform']}
      position="absolute"
      opacity={on ? 1 : 0}
      scale={on ? 1 : 0.6}
    >
      {children}
    </View>
  );
}

type MarkProps<Value> = { readonly value: Value; readonly busy: boolean };

export type Checked = boolean | 'some';

export function BoxMark({ value, busy }: MarkProps<Checked>) {
  return (
    <MarkFrame filled round={false} on={value !== false} busy={busy}>
      <Appears on={value === true}>
        <Check size="$icon.small" strokeWidth={thick} color="$onAccent" />
      </Appears>
      <Appears on={value === 'some'}>
        <Minus size="$icon.small" strokeWidth={thick} color="$onAccent" />
      </Appears>
    </MarkFrame>
  );
}

export function RoundMark({ value, busy }: MarkProps<boolean>) {
  return (
    <MarkFrame round filled={false} on={value} busy={busy}>
      <Appears on={value}>
        <View width="$2.5" height="$2.5" rounded="$round" bg="$accent" />
      </Appears>
    </MarkFrame>
  );
}
