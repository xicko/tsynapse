import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

const firstLength = 4_000;
const growth = 5;
const longestLine = 500;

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
        <Button self="flex-start" onPress={() => setLength(length * growth)}>
          {`Show more (${hidden.toLocaleString()} characters above)`}
        </Button>
      ) : null}
      <PlainText code fontSize="$2" color={shown ? '$color' : '$textMuted'}>
        {shown || 'No output'}
      </PlainText>
    </YStack>
  );
}
