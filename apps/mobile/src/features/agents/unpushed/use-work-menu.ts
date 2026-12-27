import type { Node, UnfinishedCode } from '@tsynapse/api';
import { Bot, Copy, MessageSquare, SquareTerminal, Upload } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';

import { copyText } from '@/components/copy-text';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

import { startInHref } from '../agent-routes';
import { openSession } from '../open-agent';
import { agentObstacle } from '../start/agent-obstacle';
import { useProviders } from '../use-providers';

import { lastPart } from './unpushed-words';

const agentsLastFor = 5 * 60_000;

function whyNotPush(hasRemote: boolean, isPending: boolean): string | undefined {
  if (!hasRemote) return 'The repository has no remote yet';
  return isPending ? 'One push at a time' : undefined;
}

type Pushing = { readonly push: (work: UnfinishedCode) => void; readonly isPending: boolean };

export function useWorkMenu(node: Node, { push, isPending }: Pushing) {
  const { openOn } = useNewTerminal();
  const { data } = useProviders(agentsLastFor);
  const agents = (data?.items ?? []).filter(({ nodeId }) => nodeId === node.id);
  const [host] = hostsOf([node]);
  return (work: UnfinishedCode): readonly MenuItem[] => {
    const { repository, folder, branch, sessionId, hasRemote, pushedAs } = work;
    const place = folder ?? repository;
    const here = folder ? 'here' : `in ${lastPart(repository)}`;
    return [
      ...(pushedAs
        ? [
            {
              name: 'copy-pushed',
              label: 'Copy the pushed branch',
              icon: Copy,
              run: () => void copyText(pushedAs, 'Branch'),
            },
          ]
        : [
            {
              name: 'push',
              label: 'Push to a new branch',
              icon: Upload,
              blocked: whyNotPush(hasRemote, isPending),
              run: () => push(work),
            },
          ]),
      ...(sessionId
        ? [
            {
              name: 'session',
              label: 'Open the last agent here',
              icon: MessageSquare,
              run: () => openSession(sessionId),
            },
          ]
        : []),
      {
        name: 'agent',
        label: `Start an agent ${here}`,
        icon: Bot,
        blocked: agentObstacle(agents, place),
        run: () => router.push(startInHref(node.id, place)),
      },
      {
        name: 'terminal',
        label: `Open a terminal ${here}`,
        icon: SquareTerminal,
        blocked: host?.obstacle?.title,
        run: () => void openOn(node, { directory: place }),
      },
      ...(branch
        ? [
            {
              name: 'copy-branch',
              label: 'Copy the branch',
              icon: Copy,
              run: () => void copyText(branch, 'Branch'),
            },
          ]
        : []),
      {
        name: 'copy-path',
        label: 'Copy the path',
        icon: Copy,
        run: () => void copyText(place, 'Path'),
      },
    ];
  };
}
