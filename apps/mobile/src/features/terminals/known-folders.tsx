import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Group, Row, Section } from '@tsynapse/ui';
import { useState } from 'react';
import type { LayoutChangeEvent } from 'react-native';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { findFolders, isFullPath } from '@/features/agents/start/find-folders';
import { useAgentFolders } from '@/features/agents/start/folder-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { useItemsOf } from '@/queries/items-of';

import { placeOf, useFolderStore } from './folder-store';
import { useFolderCompletion } from './terminals-queries';

const mostCompleted = 6;
const none: readonly string[] = [];

export const lastPart = (path: string) => path.split(/[\\/]/).at(-1) ?? '';

type FoldersProps = {
  readonly nodeId: Node['id'];
  readonly typed: string;
  readonly busy: boolean;
  readonly onOpen: (folder: string) => void;
  readonly onPick: (folder: string) => void;
};

function useKnown(nodeId: Node['id'], typed: string) {
  const { hubUrl } = useHub();
  const used = useFolderStore(({ byPlace }) => byPlace[placeOf(hubUrl, nodeId)]) ?? none;
  const node = useNodes().data?.find(({ id }) => id === nodeId);
  const { data, isLoading } = useAgentFolders(
    nodeId,
    node?.capabilities.includes('agent') === true,
  );
  const words = isFullPath(typed) ? undefined : typed;
  if (words === undefined) return { used: none, repositories: none, isLooking: false };
  return {
    isLooking: isLoading,
    used: findFolders(
      used.map((path) => ({ path })),
      words,
      none,
    ),
    repositories: findFolders(data?.items ?? [], words, used),
  };
}

type KnownProps = Pick<FoldersProps, 'busy' | 'onOpen'> & {
  readonly label: string;
  readonly folders: readonly string[];
};

function Known({ label, folders, busy, onOpen }: KnownProps) {
  if (folders.length === 0) return null;
  return (
    <Section label={label}>
      <Group>
        {folders.map((folder) => (
          <Row
            key={folder}
            title={revealHidden(lastPart(folder) || folder)}
            detail={revealHidden(folder)}
            label={t`Open in ${folder}`}
            icon="shell"
            trailing={null}
            disabled={busy}
            onPress={() => onOpen(folder)}
          />
        ))}
      </Group>
    </Section>
  );
}

type CompletionProps = Pick<FoldersProps, 'nodeId' | 'typed' | 'onPick'>;

export function FolderCompletion({ nodeId, typed, onPick }: CompletionProps) {
  const folders = useItemsOf(useFolderCompletion(nodeId, typed), t`folders`);
  const start = lastPart(typed.trim().toLowerCase());
  const others = folders.filter(
    (folder) => folder !== typed && lastPart(folder.toLowerCase()).startsWith(start),
  );
  if (others.length === 0) return null;
  return (
    <Group>
      {others.slice(0, mostCompleted).map((folder) => (
        <Row
          key={folder}
          title={folder}
          label={t`Use ${folder}`}
          icon="folder"
          trailing={null}
          onPress={() => onPick(folder)}
        />
      ))}
    </Group>
  );
}

export function KnownFolders({ nodeId, typed, busy, onOpen, onPick }: FoldersProps) {
  const { used, repositories, isLooking } = useKnown(nodeId, typed);
  const knowsNone = !isLooking && used.length + repositories.length === 0;
  const [tallest, setTallest] = useState(0);
  const keepRoom = ({ nativeEvent }: LayoutChangeEvent) => {
    const { height } = nativeEvent.layout;
    setTallest((before) => Math.max(before, height));
  };
  return (
    <YStack gap="$4" minH={tallest} onLayout={keepRoom}>
      {typed.trim() !== '' || knowsNone ? (
        <FolderCompletion nodeId={nodeId} typed={typed} onPick={onPick} />
      ) : null}
      <Known label={t`Used last`} folders={used} busy={busy} onOpen={onOpen} />
      <Known label={t`Repositories`} folders={repositories} busy={busy} onOpen={onOpen} />
    </YStack>
  );
}
