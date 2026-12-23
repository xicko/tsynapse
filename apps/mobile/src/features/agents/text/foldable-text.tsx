import { Button, SmoothHeight } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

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

function whatIsHidden({ hiddenLines, hiddenCharacters }: FoldedText): string {
  return hiddenLines > 0
    ? `Show ${hiddenLines.toLocaleString('en')} more ${hiddenLines === 1 ? 'line' : 'lines'}`
    : `Show ${hiddenCharacters.toLocaleString('en')} more characters`;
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
        <Button
          look="ghost"
          px="$2"
          ml="$-2"
          color="$textMuted"
          aria-expanded={unfolded}
          onPress={() => toggle(id)}
        >
          {unfolded ? 'Show less' : whatIsHidden(folded)}
        </Button>
      ) : null}
    </YStack>
  );
}
