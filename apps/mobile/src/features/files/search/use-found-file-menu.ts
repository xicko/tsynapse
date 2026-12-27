import { t } from '@lingui/core/macro';
import type { FoundFile, Node } from '@tsynapse/api';
import { Bot, Copy, Download, SquareTerminal } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';

import { copyText } from '@/components/copy-text';
import { startInHref } from '@/features/agents/agent-routes';
import { agentObstacle } from '@/features/agents/start/agent-obstacle';
import { useProviders } from '@/features/agents/use-providers';
import { useThisDevice } from '@/features/settings/use-this-device';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

import { folderOf } from './search-words';
import { useGetHere } from './use-get-here';

const agentsLastFor = 5 * 60_000;

export function useFoundFileMenu(node: Pick<Node, 'id' | 'displayName'>) {
  const { openOn } = useNewTerminal();
  const { data } = useProviders(agentsLastFor);
  const { data: device } = useThisDevice();
  const getHere = useGetHere(node);
  const agents = (data?.items ?? []).filter(({ nodeId }) => nodeId === node.id);
  return (file: FoundFile): readonly MenuItem[] => {
    const folder = folderOf(file);
    const isElsewhere = device !== undefined && device.deviceId !== node.id;
    const get: MenuItem = {
      name: 'get',
      label: t`Get it here`,
      icon: Download,
      run: () => void getHere(file),
    };
    return [
      ...(isElsewhere && !file.isFolder ? [get] : []),
      {
        name: 'copy-path',
        label: t`Copy the path`,
        icon: Copy,
        run: () => void copyText(file.path, t`Path`),
      },
      {
        name: 'terminal',
        label: t`Open a terminal here`,
        icon: SquareTerminal,
        run: () => void openOn(node, { directory: folder }),
      },
      {
        name: 'agent',
        label: t`Start an agent here`,
        icon: Bot,
        blocked: agentObstacle(agents, folder),
        run: () => router.push(startInHref(node.id, folder)),
      },
    ];
  };
}
