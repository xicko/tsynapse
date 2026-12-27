import type { Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { useNode } from '@/features/nodes/nodes-queries';

import { useAgentWatch, useChangeAgentWatch } from './agent-watch-queries';

export function AgentWatchSwitch({ device }: { readonly device: Device }) {
  const node = useNode(device.id);
  const canTell = node?.connected === true && node.capabilities.includes('terminal');
  const watch = useAgentWatch(device.id, canTell);
  const { mutate, isPending } = useChangeAgentWatch(device.displayName);
  if (!canTell || !watch?.available) return null;
  return (
    <Group>
      <SwitchRow
        label="Say when Claude Code in a terminal waits"
        hint={watch.unreadable ? 'Its settings there hold a mistake' : undefined}
        value={watch.on}
        saving={isPending}
        disabled={isPending || watch.unreadable === true}
        onChange={(on) => mutate({ nodeId: device.id, on })}
      />
    </Group>
  );
}
