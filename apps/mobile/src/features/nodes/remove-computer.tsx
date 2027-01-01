import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';

import { DeleteButton } from '@/components/delete-button';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { nodeKeys } from './keys';

const longAway = 7 * 24 * 60 * 60_000;

export function isRemovable({ connected, disconnectedAt, leftTailnet }: Node, now: number) {
  if (connected) return false;
  return leftTailnet === true || (!!disconnectedAt && now - Date.parse(disconnectedAt) > longAway);
}

function useRemoveComputer(nodeId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: nodeKeys.remove(nodeId),
    mutationFn: () => api.DELETE('/nodes/{nodeId}', { params: { path: { nodeId } } }),
    onError: (error) => showFailure(t`Not removed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: nodeKeys.list }),
  });
}

type RemoveComputerProps = { readonly node: Node; readonly onRemoved?: () => void };

export function RemoveComputer({ node, onRemoved }: RemoveComputerProps) {
  const { mutate, isPending } = useRemoveComputer(node.id);
  const remove = async () => {
    const agreed = await confirm({
      title: t`Remove ${{ displayName: node.displayName }}?`,
      message: t`It loses what you allowed. While tsynapse runs there, it appears again.`,
      confirmLabel: t`Remove`,
      icon: 'delete',
      because: 'lost',
    });
    if (agreed) mutate(undefined, { onSuccess: () => onRemoved?.() });
  };
  return (
    <DeleteButton busy={isPending} onPress={() => void remove()}>
      {t`Remove ${{ displayName: node.displayName }}`}
    </DeleteButton>
  );
}
