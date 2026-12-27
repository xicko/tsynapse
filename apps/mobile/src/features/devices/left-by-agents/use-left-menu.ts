import type { AgentLeftover, Node } from '@tsynapse/api';
import { Copy, MessageSquare, SquareTerminal } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { openSession } from '@/features/agents/open-agent';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

export function useLeftMenu(node: Node) {
  const { openOn } = useNewTerminal();
  const [host] = hostsOf([node]);
  return ({ folder, sessionId }: AgentLeftover): readonly MenuItem[] => [
    ...(sessionId
      ? [
          {
            name: 'session',
            label: 'Open the session',
            icon: MessageSquare,
            run: () => openSession(sessionId),
          },
        ]
      : []),
    {
      name: 'terminal',
      label: 'Open a terminal here',
      icon: SquareTerminal,
      blocked: host?.obstacle?.title,
      run: () => void openOn(node, { directory: folder }),
    },
    {
      name: 'copy-path',
      label: 'Copy the path',
      icon: Copy,
      run: () => void copyText(folder, 'Path'),
    },
  ];
}
