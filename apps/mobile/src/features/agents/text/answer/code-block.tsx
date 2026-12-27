import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { IconButton, scale, Text } from '@tsynapse/ui';
import { Sideways } from '@tsynapse/ui/content/sideways';
import { memo } from 'react';
import { XStack, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { PlainText } from '@/components/plain-text-view';

import { languageName } from '../markdown/languages';

const linesPerPiece = 40;
const longestLine = 1_000;
const inside = {
  paddingHorizontal: scale.space[3],
  paddingBottom: scale.space[3],
} as const;

const CodePiece = memo(function CodePiece({ children }: { readonly children: string }) {
  return (
    <PlainText code fontSize="$2" lineHeight="$2" color="$color">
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
    <YStack
      rounded="$4"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      bg="$surface"
      overflow="hidden"
    >
      <XStack height="$true" shrink={0} items="center" justify="space-between" pl="$3">
        <Text fontSize="$1" color="$textMuted" select="none">
          {title}
        </Text>
        <IconButton
          label={t`Copy code`}
          icon={Copy}
          onPress={() => void copyText(children, t`Code`)}
        />
      </XStack>
      {isWrapped ? (
        <YStack px="$3" pb="$3">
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
