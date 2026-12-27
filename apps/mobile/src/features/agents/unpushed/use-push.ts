import { t } from '@lingui/core/macro';
import type { Node, UnfinishedCode, UnfinishedCodePush } from '@tsynapse/api';
import { confirm, showToast } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';

import { revealHidden } from '@/components/plain-text';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

import { pushQuestion } from './push-words';
import { keyOf } from './unpushed-words';

export type Doing = { readonly key: string; readonly text: string };

type Push = { readonly work: UnfinishedCode; readonly seen?: string };

export function usePush({ id: nodeId }: Node) {
  const { api } = useHub();
  const client = useQueryClient();
  const { mutate, isPending, variables } = useSingleMutation({
    mutationKey: agentKeys.push(nodeId),
    mutationFn: ({ work: { repository, folder, branch }, seen }: Push) =>
      unwrap(
        api.POST('/unfinished-code/push', {
          body: { nodeId, folder: folder ?? repository, ...(!folder && { branch }), seen },
        }),
      ),
    onError: (error) => showFailure(t`Not pushed`, error),
    onSuccess: ({ pushed, branch }) => {
      if (!pushed) return;
      showToast({ title: t`Pushed to a new branch`, message: revealHidden(branch) });
      return client.invalidateQueries({ queryKey: agentKeys.unpushedOn(nodeId) });
    },
  });
  const ask = async (work: UnfinishedCode, push: UnfinishedCodePush, title: string) => {
    if (push.pushed) return;
    const agreed = await confirm({
      title,
      message: pushQuestion(push),
      confirmLabel: t`Push`,
      icon: 'push',
      because: 'outside',
    });
    if (!agreed) return;
    mutate(
      { work, seen: push.seal },
      { onSuccess: (next) => void ask(work, next, t`It changed. Push it as it is now?`) },
    );
  };
  const push = (work: UnfinishedCode) =>
    mutate({ work }, { onSuccess: (first) => void ask(work, first, t`Push this work?`) });
  const doing: Doing | undefined =
    isPending && variables
      ? {
          key: keyOf(variables.work),
          text: variables.seen ? t`Pushing…` : t`Looking at the files…`,
        }
      : undefined;
  return { push, isPending, doing };
}
