import type { Folder, FolderComputer, FolderState, Node } from '@tsynapse/api';
import { Button, Card, confirm, PlatformIcon, StatusDot } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import type { ReactNode } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { AddAgain } from './add-again';
import { useRemoveFolder } from './folder-queries';
import { stateOf, type ComputerState } from './folder-state';
import { canBeAddedAgain, countOf } from './folder-text';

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
    <XStack gap="$3" px="$4" py="$3" borderTopWidth="$line.hairline" borderColor="$borderColor">
      <PlatformIcon platform={node?.os} />
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {node?.displayName ?? 'Another computer'}
        </Text>
        <PlainText fontSize="$2" color="$textMuted">
          {computer.path}
        </PlainText>
        <XStack gap="$2">
          <View height={18} justify="center">
            <StatusDot tone={tone} />
          </View>
          <Text
            flex={1}
            fontSize="$2"
            lineHeight={18}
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
      title: `Stop syncing ${name}?`,
      message:
        'The files stay on every computer. From then on a change stays on the computer where it is made.',
      confirmLabel: 'Stop',
      destroys: true,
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
          {`On ${countOf(computers.length, 'computer')}`}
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
      <XStack
        justify="flex-end"
        flexWrap="wrap"
        gap="$2"
        px="$4"
        py="$3"
        borderTopWidth="$line.hairline"
        borderColor="$borderColor"
      >
        <Button
          look="outline"
          px="$3"
          aria-label={`Stop syncing ${name}`}
          busy={isPending}
          onPress={() => void stop()}
        >
          Stop
        </Button>
        <Button
          look="outline"
          px="$3"
          aria-label={`Change ${name}`}
          onPress={() => void openSheet('folder-sheet', { folderId: id })}
        >
          Change
        </Button>
      </LinedRow>
    </Card>
  );
}
