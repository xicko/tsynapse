import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { SquareTerminal } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { useDeviceMenu } from '@/features/devices/use-device-menu';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

export type ComputerAction = MenuItem & { readonly busy?: boolean };

const reaching = new Set(['screen', 'shell', 'wake']);

export function useComputerActions(device: Device, directory?: string): readonly ComputerAction[] {
  const items = useDeviceMenu(device);
  const { data: nodes = [] } = useNodes();
  const { openOn, openingOn } = useNewTerminal();
  const actions: readonly ComputerAction[] = items.filter(
    ({ name, blocked }) =>
      reaching.has(name) && (blocked === undefined || (name === 'wake' && !device.online)),
  );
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
