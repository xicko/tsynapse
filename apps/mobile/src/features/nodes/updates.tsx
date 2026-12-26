import type { Node } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';
import { Text, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { sentence } from './capabilities';
import { nodeKeys } from './keys';

type Update = NonNullable<Node['update']>;
type Tone = '$textMuted' | '$warningText' | '$dangerText';
type Told = { readonly title: string; readonly detail?: string | undefined; readonly tone: Tone };

function tell({ state, reason, automatic }: Update, connected: boolean): Told | undefined {
  const detail = reason ? sentence(reason) : undefined;
  switch (state) {
    case 'updating':
      return { title: 'Updating', detail, tone: '$textMuted' };
    case 'waiting': {
      const title = connected
        ? 'Updates when nothing runs there'
        : 'Updates when it is connected again';
      return { title, detail: connected ? detail : undefined, tone: '$textMuted' };
    }
    case 'failed':
      return { title: `Update failed: ${reason ?? 'no reason given'}`, tone: '$dangerText' };
    case 'manual':
      return { title: 'Does not update by itself', detail, tone: '$warningText' };
    case 'off':
      if (automatic !== undefined) return undefined;
      return { title: 'Updates were turned off there', detail, tone: '$textMuted' };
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
    onError: (error) => showFailure('Not changed', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: nodeKeys.list }),
  });
}

function FollowSwitch({ node, automatic }: { readonly node: Node; readonly automatic: boolean }) {
  const { mutate, isPending } = useFollow(node.id);
  return (
    <Group>
      <SwitchRow
        label="Update by itself"
        hint={automatic ? undefined : 'It stays on its version'}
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
    <YStack gap="$1" aria-live="polite">
      <Text fontSize="$2" fontWeight="500" color={told.tone} select="text">
        {told.title}
      </Text>
      {told.detail ? (
        <Text fontSize="$2" color="$textMuted" select="text">
          {told.detail}
        </Text>
      ) : null}
    </YStack>
  );
}

export function UpdateSwitch({ node }: NodeProps) {
  const automatic = node.update?.automatic;
  return automatic === undefined ? null : <FollowSwitch node={node} automatic={automatic} />;
}
