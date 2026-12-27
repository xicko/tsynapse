import { plural, t } from '@lingui/core/macro';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

const firstLength = 4_000;
const growth = 5;
const longestLine = 500;
const showAbove = (characters: number) =>
  plural(characters, {
    one: 'Show # more character above',
    other: 'Show # more characters above',
  });

function startOfTail(printed: string, length: number): number {
  const cut = printed.length - length;
  if (cut <= 0) return 0;
  const lineEnd = printed.slice(cut, cut + longestLine).indexOf('\n');
  return lineEnd === -1 ? cut : cut + lineEnd + 1;
}

export function PrintedText({ children }: { readonly children: string }) {
  const [length, setLength] = useState(firstLength);
  const hidden = startOfTail(children, length);
  const shown = children.slice(hidden).trimEnd();
  return (
    <YStack gap="$2">
      {hidden > 0 ? (
        <ShowMore
          more={hidden}
          step={length * (growth - 1)}
          inWords={showAbove}
          onPress={() => setLength(length * growth)}
        />
      ) : null}
      <PlainText code fontSize="$2" color={shown ? '$color' : '$textMuted'}>
        {shown || t`No output`}
      </PlainText>
    </YStack>
  );
}
