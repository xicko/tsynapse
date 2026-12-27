import type { AgentWatch, Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { providerName } from '@/features/agents/names';
import { useNode } from '@/features/nodes/nodes-queries';

import { useAgentWatch, useChangeAgentWatch } from './agent-watch-queries';

function hintOf({ on, unreadable, asksFirst, silent = [] }: AgentWatch): string | undefined {
  if (unreadable) return 'The settings of an agent there hold a mistake';
  if (!on) return 'For the ones in its terminals';
  const [later] = silent;
  if (later) return `${providerName(later)} came later. Turn this off and on for it`;
  return asksFirst ? 'Codex asks for a yes at its next start' : undefined;
}

export function AgentWatchSwitch({ device }: { readonly device: Device }) {
  const node = useNode(device.id);
  const canTell = node?.connected === true && node.capabilities.includes('terminal');
  const watch = useAgentWatch(device.id, canTell);
  const { mutate, isPending } = useChangeAgentWatch(device.displayName);
  if (!canTell || !watch?.available) return null;
  return (
    <Group>
      <SwitchRow
        label="Tell when agents wait"
        icon="shell"
        hint={hintOf(watch)}
        value={watch.on}
        saving={isPending}
        disabled={isPending || watch.unreadable === true}
        onChange={(on) => mutate({ nodeId: device.id, on })}
      />
    </Group>
  );
}
