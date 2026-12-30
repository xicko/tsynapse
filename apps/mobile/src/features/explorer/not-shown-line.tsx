import { plural } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import type { NotShown } from './provider';

function sentenceOf({ count, why }: NotShown): string {
  switch (why) {
    case 'leads_out':
      return plural(count, {
        one: '# item is not shown: its name points outside of this archive.',
        other: '# items are not shown: their names point outside of this archive.',
      });
    case 'twice':
      return plural(count, {
        one: '# item is not shown: its name is in this archive twice.',
        other: '# items are not shown: their names are in this archive twice.',
      });
    case 'too_long':
      return plural(count, {
        one: '# item is not shown: its name is too long.',
        other: '# items are not shown: their names are too long.',
      });
    case 'several':
      return plural(count, {
        one: '# item is not shown: its name cannot be used here.',
        other: '# items are not shown: their names cannot be used here.',
      });
  }
}

type NotShownLineProps = { readonly notShown: NotShown | undefined };

export function NotShownLine({ notShown }: NotShownLineProps) {
  if (!notShown) return null;
  return (
    <YStack px={pageEdge} py="$2">
      <Text fontSize="$2" color="$textMuted">
        {sentenceOf(notShown)}
      </Text>
    </YStack>
  );
}
