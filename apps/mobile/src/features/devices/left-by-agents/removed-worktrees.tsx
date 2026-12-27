import { t } from '@lingui/core/macro';
import type { Node, RemovedWorktree } from '@tsynapse/api';
import { Copy, Undo2 } from '@tamagui/lucide-icons';
import { type MenuItem, Row, Section, showMenu, Text } from '@tsynapse/ui';
import { FirstRows } from '@tsynapse/ui/show/first-rows';

import { copyText } from '@/components/copy-text';
import { formatBytes } from '@/features/files/file-facts';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useBringBack } from './left-by-agents-queries';
import { nameOf } from './left-by-agents-words';

const fewRemoved = 5;

type RemovedRowProps = {
  readonly node: Node;
  readonly removed: RemovedWorktree;
  readonly now: number;
};

function RemovedRow({ node, removed, now }: RemovedRowProps) {
  const { mutate, isPending } = useBringBack(node.id, removed);
  const name = nameOf(removed);
  const size = formatBytes(removed.sizeBytes);
  const detail = t`Removed ${{ timeAgo: timeAgo(removed.removedAt, now) }}`;
  const actions: readonly MenuItem[] = [
    { name: 'bring-back', label: t`Bring back`, icon: Undo2, run: () => mutate() },
    {
      name: 'copy-path',
      label: t`Copy the path`,
      icon: Copy,
      run: () => void copyText(removed.folder, t`Path`),
    },
  ];
  return (
    <Row
      icon="removedWorktree"
      title={name}
      titleLines={2}
      detail={detail}
      label={[name, size, detail].join(', ')}
      trailing={
        <Text fontSize="$2" color="$textMuted">
          {size}
        </Text>
      }
      busy={isPending}
      actions={actions}
      onPress={(event) => showMenu(name, actions, event)}
    />
  );
}

type RemovedWorktreesProps = {
  readonly node: Node;
  readonly removed: readonly RemovedWorktree[];
};

export function RemovedWorktrees({ node, removed }: RemovedWorktreesProps) {
  const now = useNow();
  if (removed.length === 0) return null;
  return (
    <Section label={t`Removed in the last 30 days`}>
      <FirstRows items={removed} few={fewRemoved}>
        {(one) => <RemovedRow key={one.folder} node={node} removed={one} now={now} />}
      </FirstRows>
      <Text
        px="$1"
        fontSize="$2"
        color="$textMuted"
      >{t`All their work is on the main branch. When you bring one back, it stays for at least a day.`}</Text>
    </Section>
  );
}
