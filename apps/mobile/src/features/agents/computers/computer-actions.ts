import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { BookText, SquareTerminal } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useDeviceMenu } from '@/features/devices/use-device-menu';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';
import { useItemsOf } from '@/queries/items-of';

export type ComputerAction = MenuItem & { readonly busy?: boolean };

const reaching = new Set(['screen', 'shell', 'wake']);

export function useComputerActions(device: Device, directory?: string): readonly ComputerAction[] {
  const items = useDeviceMenu(device);
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { openOn, openingOn } = useNewTerminal();
  const actions: ComputerAction[] = items.filter(
    ({ name, blocked }) =>
      reaching.has(name) && (blocked === undefined || (name === 'wake' && !device.online)),
  );
  if (directory && nodes.some(({ id, connected }) => id === device.id && connected)) {
    actions.push({
      name: 'instructions',
      label: t`Instructions`,
      icon: BookText,
      run: () =>
        router.push({
          pathname: '/settings/instructions',
          params: { computer: device.id, folder: directory },
        }),
    });
  }
  const host = hostsOf(nodes).find(({ node }) => node.id === device.id);
  if (!host || host.obstacle) return actions;
  const terminal: ComputerAction = {
    name: 'terminal',
    label: t`Open terminal`,
    icon: SquareTerminal,
    busy: openingOn === device.id,
    run: () => void openOn(host.node, { directory }),
  };
  return [...actions, terminal];
}
