import type { AgentChange } from '@tsynapse/api';
import { ChevronDown, ChevronRight } from '@tamagui/lucide-icons';
import { Button, oneOff, Reveal } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { LineCounts } from '../sessions/steps/diff-view';
import { revealHidden } from '../text/plain-text';

import { nameAndFolder } from './counts';

const kinds: Readonly<Record<AgentChange['kind'], string>> = {
  create: 'New',
  change: 'Changed',
  delete: 'Deleted',
  move: 'Moved',
};

type FileFoldProps = {
  readonly file: Pick<AgentChange, 'kind' | 'path' | 'added' | 'removed'>;
  readonly open: boolean;
  readonly note?: string | undefined;
  readonly onToggle: (path: string) => void;
  readonly children: ReactNode;
};

export function FileFold({ file, open, note, onToggle, children }: FileFoldProps) {
  const { kind, path, added, removed } = file;
  const { name, folder } = nameAndFolder(path);
  const Chevron = open ? ChevronDown : ChevronRight;
  const about = [kinds[kind], folder].filter(Boolean).join(' · ');
  const facts = [revealHidden(path), kinds[kind], `${added} added`, `${removed} removed`, note];
  return (
    <YStack borderBottomWidth="$line.hairline" borderColor="$borderColor">
      <Button
        look="ghost"
        height="auto"
        minH={oneOff(56, 'two lines of text with some air')}
        mx="$-2"
        px="$2"
        py="$2"
        justify="flex-start"
        aria-label={facts.filter(Boolean).join(', ')}
        aria-expanded={open}
        onPress={() => onToggle(path)}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Chevron size="$icon.standard" color="$textMuted" />
          <YStack flex={1} minW={0} items="flex-start">
            <Text maxW="100%" fontSize="$3" color="$color" numberOfLines={1}>
              {revealHidden(name)}
            </Text>
            <Text maxW="100%" fontSize="$1" color="$textMuted" numberOfLines={1}>
              {revealHidden(about)}
            </Text>
          </YStack>
          {note ? (
            <Text fontSize="$1" fontWeight="600" color="$warningText">
              {note}
            </Text>
          ) : null}
          <LineCounts added={added} removed={removed} />
        </XStack>
      </Button>
      <Reveal open={open}>
        <YStack pb="$3">{children}</YStack>
      </Reveal>
    </YStack>
  );
}
