import { plural, t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { useMemo } from 'react';
import { YStack } from 'tamagui';

import { Blocks } from '../text/answer/answer-blocks';
import { useShownPart } from '../text/answer/shown-part';
import { parseBlocks } from '../text/markdown/parse-blocks';

import { withoutNotes } from './pull-words';

const partsAtOnce = 60;

export function MarkedBody({ children }: { readonly children: string }) {
  const { blocks, notes } = useMemo(() => {
    const { text, notes } = withoutNotes(children);
    return { blocks: parseBlocks(text), notes };
  }, [children]);
  const { shown, more } = useShownPart(blocks, partsAtOnce, t`the text`);
  return (
    <YStack gap="$3" minW={0} maxW="100%">
      <Blocks blocks={shown} growing={false} />
      {more}
      {notes > 0 ? (
        <Text fontSize="$1" color="$textMuted">
          {plural(notes, {
            one: 'One note is left out, which GitHub hides, too.',
            other: '# notes are left out, which GitHub hides, too.',
          })}
        </Text>
      ) : null}
    </YStack>
  );
}
