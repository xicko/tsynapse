import type { AgentPullRequestAnswer, AgentWholePullRequest } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { mergeText, whyNotDone } from './merge-words';

export type PullPlace = {
  readonly projectId: string;
  readonly number: number;
  readonly nodeId: string;
  readonly directory: string;
};

export type LoadedPullRequest = AgentWholePullRequest & Pick<AgentPullRequestAnswer, 'mayChange'>;

function useLookAgain({ projectId, number }: PullPlace) {
  const queryClient = useQueryClient();
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: agentKeys.pull(projectId, number), exact: true }),
      queryClient.invalidateQueries({ queryKey: agentKeys.pulls(projectId) }),
    ]);
}

export function useGitHubChanges(place: PullPlace, mayChange: boolean) {
  const { api } = useHub();
  const { nameOf } = useComputers();
  const { nodeId } = place;
  const lookAgain = useLookAgain(place);
  const { mutateAsync, isPending } = useSingleMutation({
    mutationKey: agentKeys.allowGitHub(nodeId),
    mutationFn: (allowed: boolean) =>
      unwrap(
        api.PUT('/agent-github-changes/{nodeId}', {
          params: { path: { nodeId } },
          body: { allowed },
        }),
      ),
    onSettled: lookAgain,
  });
  const allow = (allowed: boolean) =>
    mutateAsync(allowed).then(
      () => true,
      (error: unknown) => {
        showFailure(allowed ? 'It was not allowed' : 'It is still allowed', error);
        return false;
      },
    );
  const askFirst = async (): Promise<boolean> => {
    if (mayChange) return true;
    const sure = await confirm({
      title: `Comment and merge through ${nameOf(nodeId)}?`,
      message:
        'It uses the GitHub login of that computer, and only when you press for it here. You can turn it off again below the comments.',
      confirmLabel: 'Allow',
    });
    return sure && allow(true);
  };
  return { askFirst, takeBack: () => void allow(false), isPending };
}

export function useMerge(place: PullPlace, pull: LoadedPullRequest) {
  const { api } = useHub();
  const { nameOf } = useComputers();
  const { projectId, number, nodeId, directory } = place;
  const { askFirst } = useGitHubChanges(place, pull.mayChange);
  const lookAgain = useLookAgain(place);
  const { mutate, isPending } = useSingleMutation({
    mutationKey: agentKeys.mergePull(projectId, number),
    mutationFn: () =>
      unwrap(
        api.POST('/agent-projects/{projectId}/pull-requests/{number}/merge', {
          params: { path: { projectId, number } },
          body: { nodeId, directory, head: pull.head, method: pull.merge.method ?? 'merge' },
        }),
      ),
    onSuccess: (done) => {
      if (done.hindrance) {
        showToast({ title: 'It was not merged', message: whyNotDone(done), tone: 'error' });
      } else {
        showToast({ title: `#${number} is merged into ${revealHidden(pull.base)}` });
      }
    },
    onError: (error) => showFailure('The merge is not confirmed', error),
    onSettled: lookAgain,
  });
  const askAndMerge = async () => {
    if (!(await askFirst())) return;
    const sure = await confirm({
      title: `Merge #${number} into ${revealHidden(pull.base)}?`,
      message: mergeText(pull, nameOf(nodeId)),
      confirmLabel: 'Merge',
    });
    if (sure) mutate();
  };
  return { askAndMerge, isPending };
}

export function useComment(place: PullPlace) {
  const { api } = useHub();
  const { projectId, number, nodeId, directory } = place;
  const lookAgain = useLookAgain(place);
  return useSingleMutation({
    mutationKey: agentKeys.commentOnPull(projectId, number),
    mutationFn: async (text: string) => {
      const done = await unwrap(
        api.POST('/agent-projects/{projectId}/pull-requests/{number}/comments', {
          params: { path: { projectId, number } },
          body: { nodeId, directory, text },
        }),
      );
      if (done.hindrance) throw new Error(whyNotDone(done));
    },
    onSettled: lookAgain,
  });
}
