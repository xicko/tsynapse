import { plural, t } from '@lingui/core/macro';
import type { Folder, FolderComputer, FolderState, Node } from '@tsynapse/api';
import { Button, Card, confirm, PlatformIcon, scale, StatusDot, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { PenLine } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { QuietButton } from '@/components/quiet-button';
import { PlainText } from '@/components/plain-text-view';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { AddAgain } from './add-again';
import { useRemoveFolder } from './folder-queries';
import { stateOf, type ComputerState } from './folder-state';
import { canBeAddedAgain } from './folder-text';

type ComputerProps = {
  readonly computer: FolderComputer;
  readonly node: Node | undefined;
  readonly state: ComputerState;
  readonly children?: ReactNode;
};

const colors = { danger: '$dangerText', success: '$successText' } as const;

function Computer({ computer, node, state, children }: ComputerProps) {
  const { tone, words } = state;
  return (
    <LinedRow items="flex-start">
      <PlatformIcon platform={node?.os} />
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {node?.displayName ?? t`Another computer`}
        </Text>
        <PlainText fontSize="$2" color="$textMuted">
          {computer.path}
        </PlainText>
        <XStack gap="$2">
          <View height={scale.lineHeight[2]} justify="center">
            <StatusDot tone={tone} />
          </View>
          <Text
            flex={1}
            fontSize="$2"
            lineHeight="$2"
            color={tone === 'danger' || tone === 'success' ? colors[tone] : '$textMuted'}
          >
            {words}
          </Text>
        </XStack>
        {children}
      </YStack>
    </LinedRow>
  );
}

type FolderCardProps = {
  readonly folder: Folder;
  readonly nodes: readonly Node[];
  readonly states: readonly FolderState[];
};

export function FolderCard({ folder, nodes, states }: FolderCardProps) {
  const { id, name, computers } = folder;
  const now = useNow();
  const { mutate, isPending } = useRemoveFolder(id);
  const stop = async () => {
    const agreed = await confirm({
      title: t`Stop syncing ${name}?`,
      message: t`The files stay on every computer. From then on a change stays on the computer where it is made.`,
      confirmLabel: t`Stop`,
      icon: 'stop',
      because: 'lost',
    });
    if (agreed) mutate();
  };
  return (
    <Card p={0} gap={0} overflow="hidden">
      <YStack p="$4" gap="$0.5">
        <PlainText role="heading" fontSize="$5" fontWeight="600">
          {name}
        </PlainText>
        <Text fontSize="$2" color="$textMuted">
          {plural({ count: computers.length }, { one: 'On # computer', other: 'On # computers' })}
        </Text>
      </YStack>
      {computers.map((computer) => {
        const node = nodes.find((known) => known.id === computer.nodeId);
        return (
          <Computer
            key={computer.nodeId}
            computer={computer}
            node={node}
            state={stateOf(computer, { folder, nodes, states, now })}
          >
            {node && canBeAddedAgain(folder, computer, node) ? (
              <AddAgain folder={folder} computer={computer} name={node.displayName} />
            ) : null}
          </Computer>
        );
      })}
      <LinedRow justify="flex-end" flexWrap="wrap" gap="$2">
        <QuietButton
          icon={PenLine}
          aria-label={t`Change ${name}`}
          onPress={() => void openSheet('folder-sheet', { folderId: id })}
        >{t`Change`}</QuietButton>
        <Button
          look="outline"
          px="$3"
          aria-label={t`Stop syncing ${name}`}
          busy={isPending}
          onPress={() => void stop()}
        >{t`Stop`}</Button>
      </LinedRow>
    </Card>
  );
}
