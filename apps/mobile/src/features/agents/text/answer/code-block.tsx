import { t } from '@lingui/core/macro';
import { oneOff, quietSizes, scale, Text } from '@tsynapse/ui';
import { Sideways } from '@tsynapse/ui/content/sideways';
import { memo } from 'react';
import { XStack, YStack } from 'tamagui';

import { QuietCopy } from '@/components/copy-button';
import { PlainText } from '@/components/plain-text-view';

import { languageName } from '../markdown/languages';

const linesPerPiece = 40;
const longestLine = 1_000;
const letters = quietSizes.mouse.letters;
const lineHeight = oneOff(21, 'lines of code stand a little further apart than their letters ask');
const inside = {
  paddingHorizontal: scale.space['3.5'],
  paddingBottom: scale.space['3.5'],
} as const;

const CodePiece = memo(function CodePiece({ children }: { readonly children: string }) {
  return (
    <PlainText code fontSize={letters} lineHeight={lineHeight} color="$color">
      {children}
    </PlainText>
  );
});

function piecesOf(lines: readonly string[]): readonly string[] {
  const pieces: string[] = [];
  for (let from = 0; from < lines.length; from += linesPerPiece) {
    pieces.push(lines.slice(from, from + linesPerPiece).join('\n'));
  }
  return pieces;
}

type CodeBlockProps = { readonly language: string; readonly children: string };

export const CodeBlock = memo(function CodeBlock({ language, children }: CodeBlockProps) {
  const lines = children.split('\n');
  const pieces = piecesOf(lines).map((piece, index) => <CodePiece key={index}>{piece}</CodePiece>);
  const title = languageName(language) ?? t`Code`;
  const isWrapped = lines.some((line) => line.length > longestLine);
  return (
    <YStack rounded={scale.space['2.5']} bg="$inset" overflow="hidden">
      <XStack height="$true" shrink={0} items="center" justify="space-between" pl="$3.5" pr="$1.5">
        <Text shrink={1} fontSize="$1" color="$textQuiet" numberOfLines={1} select="none">
          {title}
        </Text>
        <QuietCopy atEnd label={t`Copy code`} text={children} />
      </XStack>
      {isWrapped ? (
        <YStack px="$3.5" pb="$3.5">
          {pieces}
        </YStack>
      ) : (
        <Sideways label={title} inside={inside}>
          <YStack>{pieces}</YStack>
        </Sideways>
      )}
    </YStack>
  );
});
