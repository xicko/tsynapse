import { t } from '@lingui/core/macro';
import { SmoothHeight } from '@tsynapse/ui';
import { QuietActions, type QuietAction } from '@tsynapse/ui/content/quiet-actions';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useMemo } from 'react';
import { YStack } from 'tamagui';

import { QuietCopy } from '@/components/copy-button';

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
  readonly actions?: readonly QuietAction[];
  readonly children: string;
};

export function LetterText({ id, writer, isOnlyOne, actions, children }: LetterTextProps) {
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
      {folded.isWhole ? null : <ShowMore quiet open={unfolded} onPress={() => toggle(id)} />}
      <QuietActions more={t`More for what ${writer} wrote`} actions={actions}>
        <QuietCopy label={t`Copy what ${writer} wrote`} text={children} />
      </QuietActions>
    </YStack>
  );
}
