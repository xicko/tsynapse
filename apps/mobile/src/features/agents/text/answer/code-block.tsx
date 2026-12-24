import { Copy } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { memo } from 'react';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';

import { languageName } from '../markdown/languages';
import { PlainText } from '../plain-text-view';

const linesPerPiece = 40;
const longestLine = 1_000;
const inside = { flexGrow: 1, paddingHorizontal: 12, paddingBottom: 12 } as const;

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
  const isWrapped = lines.some((line) => line.length > longestLine);
  return (
    <YStack rounded="$4" borderWidth={1} borderColor="$borderColor" bg="$surface" overflow="hidden">
      <XStack height={44} shrink={0} items="center" justify="space-between" pl="$3">
        <Text fontSize="$1" color="$textMuted" select="none">
          {languageName(language) ?? 'Code'}
        </Text>
        <Button
          look="ghost"
          width={44}
          height={44}
          p={0}
          icon={Copy}
          aria-label="Copy code"
          onPress={() => void copyText(children, 'Code')}
        />
      </XStack>
      {isWrapped ? (
        <YStack px="$3" pb="$3">
          {pieces}
        </YStack>
      ) : (
        <ScrollView horizontal contentContainerStyle={inside}>
          <YStack>{pieces}</YStack>
        </ScrollView>
      )}
    </YStack>
  );
});
