import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Group, Spoken, SwitchRow } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';
import { sentence } from '@/sentences/sentence';

import { nodeKeys } from './keys';
import { NodeNote } from './node-note';

type Update = NonNullable<Node['update']>;
type Tone = '$textMuted' | '$warningText' | '$dangerText';
type Told = { readonly title: string; readonly detail?: string | undefined; readonly tone: Tone };

function tell({ state, reason, automatic }: Update, connected: boolean): Told | undefined {
  const detail = reason ? sentence(reason) : undefined;
  switch (state) {
    case 'updating':
      return { title: t`Updating`, detail, tone: '$textMuted' };
    case 'waiting': {
      const title = connected
        ? t`Updates when nothing runs there`
        : t`Updates when it is connected again`;
      return { title, detail: connected ? detail : undefined, tone: '$textMuted' };
    }
    case 'failed':
      return {
        title: reason ? t`Update failed: ${reason}` : t`Update failed`,
        tone: '$dangerText',
      };
    case 'manual':
      return { title: t`Does not update by itself`, detail, tone: '$warningText' };
    case 'off':
      if (automatic !== undefined) return undefined;
      return { title: t`Updates were turned off there`, detail, tone: '$textMuted' };
    case 'current':
      return undefined;
  }
}

function useFollow(nodeId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: nodeKeys.updates(nodeId),
    mutationFn: (automatic: boolean) =>
      api.PUT('/nodes/{nodeId}/updates', { params: { path: { nodeId } }, body: { automatic } }),
    onError: (error) => showFailure(t`Not changed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: nodeKeys.list }),
  });
}

function FollowSwitch({ node, automatic }: { readonly node: Node; readonly automatic: boolean }) {
  const { mutate, isPending } = useFollow(node.id);
  return (
    <Group>
      <SwitchRow
        label={t`Update by itself`}
        icon="refresh"
        value={automatic}
        saving={isPending}
        disabled={isPending}
        onChange={mutate}
      />
    </Group>
  );
}

type NodeProps = { readonly node: Node };

export function UpdateNote({ node: { update, connected } }: NodeProps) {
  const told = update && tell(update, connected);
  if (!told) return null;
  return (
    <Spoken role="status" onlyChanges>
      <NodeNote icon="refresh" {...told} />
    </Spoken>
  );
}

export function UpdateSwitch({ node }: NodeProps) {
  const automatic = node.update?.automatic;
  return automatic === undefined ? null : <FollowSwitch node={node} automatic={automatic} />;
}
