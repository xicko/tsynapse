import type { Node } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';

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
    onError: (error) => showFailure('Not removed', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: nodeKeys.list }),
  });
}

export function RemoveComputer({ node }: { readonly node: Node }) {
  const { mutate, isPending } = useRemoveComputer(node.id);
  const remove = async () => {
    const agreed = await confirm({
      title: `Remove ${node.displayName}?`,
      message:
        'It leaves this list, and what you allowed it in the app is taken back. If tsyn node connects there again, it is back in the list.',
      confirmLabel: 'Remove',
    });
    if (agreed) mutate();
  };
  return (
    <Button
      size="$3"
      minH={44}
      self="flex-start"
      look="dangerGhost"
      busy={isPending}
      aria-label={`Remove ${node.displayName}`}
      onPress={() => void remove()}
    >
      Remove
    </Button>
  );
}
