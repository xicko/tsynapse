import { t } from '@lingui/core/macro';
import type { AgentChange } from '@tsynapse/api';
import { oneLineOrTwo, Reveal, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { LineCounts } from '../sessions/steps/diff-view';

import { nameAndFolder } from './counts';

const kinds: Readonly<Record<AgentChange['kind'], string>> = {
  create: t`New`,
  change: t`Changed`,
  delete: t`Deleted`,
  move: t`Moved`,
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
  const about = [kinds[kind], folder].filter(Boolean).join(' · ');
  const facts = [revealHidden(path), kinds[kind], t`${added} added`, t`${removed} removed`, note];
  return (
    <YStack borderBottomWidth="$line.hairline" borderColor="$borderColor">
      <FoldHead open={open} name={facts.filter(Boolean).join(', ')} onToggle={() => onToggle(path)}>
        <XStack items="center" gap="$2">
          <YStack flex={1} minW={0} items="flex-start">
            <Text maxW="100%" fontSize="$3" color="$color" numberOfLines={1}>
              {revealHidden(name)}
            </Text>
            <Text
              maxW="100%"
              text="left"
              fontSize="$1"
              color="$textMuted"
              numberOfLines={oneLineOrTwo()}
            >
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
      </FoldHead>
      <Reveal open={open}>
        <YStack pb="$3">{children}</YStack>
      </Reveal>
    </YStack>
  );
}
