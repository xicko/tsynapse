import { t } from '@lingui/core/macro';
import type { AgentLeftover, Node } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';

import { namedFirst } from '@/features/agents/text/named-first';
import { formatBytes } from '@/features/files/file-facts';

import { useClearBuilds } from './left-by-agents-queries';
import { buildBytes, nameOf } from './left-by-agents-words';

export function useBuildRemoval(node: Node, left: AgentLeftover) {
  const { mutate, isPending } = useClearBuilds(node.id, left);
  const folders = (left.builds ?? []).map(({ folder }) => folder);
  const askAndDelete = async () => {
    const name = nameOf(left);
    const size = formatBytes(buildBytes(left));
    const names = namedFirst(folders, folders.length);
    const sure = await confirm({
      title: t`Delete the build folders of ${name}?`,
      message: t`${size} comes free: ${names}. The files of the project stay. The next build there takes longer and may have to download again.`,
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (sure) mutate(folders);
  };
  const action: readonly MenuItem[] =
    folders.length > 0
      ? [
          {
            name: 'clear-builds',
            label: t`Delete build folders`,
            icon: Trash2,
            danger: true,
            run: () => void askAndDelete(),
          },
        ]
      : [];
  return { action, isPending };
}
