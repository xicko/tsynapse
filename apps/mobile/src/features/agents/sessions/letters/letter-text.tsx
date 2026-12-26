import { Copy } from '@tamagui/lucide-icons';
import { Button, SmoothHeight } from '@tsynapse/ui';
import { useMemo } from 'react';
import { XStack, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';

import { Blocks } from '../../text/answer/answer-blocks';
import { limited } from '../../text/markdown/limited';
import { parseBlocks } from '../../text/markdown/parse-blocks';
import { useUnfoldedStore } from '../../text/unfolded-store';

const partsOfOne = 40;
const partsOfSeveral = 12;

type LetterTextProps = {
  readonly id: string;
  readonly writer: string;
  readonly isOnlyOne: boolean;
  readonly children: string;
};

export function LetterText({ id, writer, isOnlyOne, children }: LetterTextProps) {
  const unfolded = useUnfoldedStore((state) => state.unfolded.has(id));
  const toggle = useUnfoldedStore((state) => state.toggle);
  const parts = isOnlyOne ? partsOfOne : partsOfSeveral;
  const blocks = useMemo(() => parseBlocks(children), [children]);
  const folded = useMemo(() => limited(blocks, parts), [blocks, parts]);
  return (
    <YStack gap="$2" minW={0}>
      <SmoothHeight>
        <YStack gap="$3" minW={0}>
          <Blocks blocks={unfolded ? blocks : folded.blocks} />
        </YStack>
      </SmoothHeight>
      <XStack gap="$2" flexWrap="wrap">
        {folded.isWhole ? null : (
          <Button
            look="outline"
            color="$textMuted"
            aria-expanded={unfolded}
            onPress={() => toggle(id)}
          >
            {unfolded ? 'Show less' : 'Show the whole text'}
          </Button>
        )}
        <Button
          look="outline"
          icon={Copy}
          color="$textMuted"
          aria-label={`Copy what ${writer} wrote`}
          onPress={() => void copyText(children, 'Text')}
        >
          Copy
        </Button>
      </XStack>
    </YStack>
  );
}
