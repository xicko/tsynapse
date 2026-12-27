import type { AgentWatch, Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { useNode } from '@/features/nodes/nodes-queries';

import { useAgentWatch, useChangeAgentWatch } from './agent-watch-queries';

function hintOf({ on, unreadable, asksFirst }: AgentWatch): string | undefined {
  if (unreadable) return 'The settings of an agent there hold a mistake';
  return on && asksFirst ? 'Codex asks for a yes at its next start' : undefined;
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
        label="Say when an agent in a terminal waits"
        hint={hintOf(watch)}
        value={watch.on}
        saving={isPending}
        disabled={isPending || watch.unreadable === true}
        onChange={(on) => mutate({ nodeId: device.id, on })}
      />
    </Group>
  );
}
