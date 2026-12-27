import { SmoothHeight } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import type { ComponentProps } from 'react';
import { View, YStack } from 'tamagui';

import { fold, type FoldedText } from './plain-text';
import { PlainText } from './plain-text-view';
import { useUnfoldedStore } from './unfolded-store';

const limits = {
  code: { lines: 6, characters: 600 },
  prose: { lines: 40, characters: 4_000 },
} as const;

type FoldableTextProps = Omit<ComponentProps<typeof PlainText>, 'children' | 'code'> & {
  readonly id: string;
  readonly children: string;
  readonly kind: keyof typeof limits;
};

const lines = ['line', 'lines'] as const;
const characters = ['character', 'characters'] as const;

function whatIsHidden({ hiddenLines, hiddenCharacters }: FoldedText) {
  return hiddenLines > 0
    ? ({ more: hiddenLines, unit: lines } as const)
    : ({ more: hiddenCharacters, unit: characters } as const);
}

export function FoldableText({ id, children, kind, ...props }: FoldableTextProps) {
  const unfolded = useUnfoldedStore((state) => state.unfolded.has(id));
  const toggle = useUnfoldedStore((state) => state.toggle);
  const folded = fold(children, limits[kind]);
  const text = (
    <PlainText code={kind === 'code'} maxW="100%" {...props}>
      {unfolded ? children : folded.shown}
    </PlainText>
  );
  const isFoldable = folded.hiddenCharacters > 0;
  return (
    <YStack items="flex-start" minW={0}>
      {isFoldable ? <SmoothHeight>{text}</SmoothHeight> : text}
      {isFoldable ? (
        <View mt="$2">
          <ShowMore {...whatIsHidden(folded)} open={unfolded} onPress={() => toggle(id)} />
        </View>
      ) : null}
    </YStack>
  );
}
