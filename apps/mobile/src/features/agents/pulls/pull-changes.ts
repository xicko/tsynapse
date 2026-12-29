import { t } from '@lingui/core/macro';
import type {
  AgentPullRequestAnswer,
  AgentPullRequestDone,
  AgentWholePullRequest,
} from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, showToast } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { useTrustRefusal } from '@/features/approvers/use-approvers';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { useComputers } from '../use-computers';

import { mergeText, whenReadyText, whyNotDone } from './merge-words';

export type PullPlace = {
  readonly projectId: string;
  readonly number: number;
  readonly nodeId: string;
  readonly directory: string;
};

export type LoadedPullRequest = AgentWholePullRequest &
  Pick<AgentPullRequestAnswer, 'mayChange' | 'mergeWhenReady' | 'repairByItself'>;

export function useLookAgain({ projectId, number }: PullPlace) {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({
      queryKey: agentKeys.pull(projectId, number),
      exact: true,
    });
    void queryClient.invalidateQueries({ queryKey: agentKeys.pulls(projectId) });
  };
}

export function useGitHubRefusal(mayChange: boolean): string | undefined {
  const refusal = useTrustRefusal();
  return mayChange ? undefined : refusal;
}

export function useGitHubChanges(place: PullPlace, mayChange: boolean) {
  const { api } = useHub();
  const { nameOf } = useComputers();
  const { nodeId } = place;
  const lookAgain = useLookAgain(place);
  const { mutateAsync, isPending } = useSingleMutation({
    mutationKey: agentKeys.allowGitHub(nodeId),
    mutationFn: (allowed: boolean) =>
      api.PUT('/agent-github-changes/{nodeId}', {
        params: { path: { nodeId } },
        body: { allowed },
      }),
    onSettled: lookAgain,
  });
  const allow = (allowed: boolean) =>
    mutateAsync(allowed).then(
      () => true,
      (error: unknown) => {
        showFailure(allowed ? t`It was not allowed` : t`It is still allowed`, error);
        return false;
      },
    );
  const askFirst = async (): Promise<boolean> => {
    if (mayChange) return true;
    const sure = await confirm({
      title: t`Comment and merge through ${nameOf(nodeId)}?`,
      message: t`It uses the GitHub account of that computer, and only for what you ask for here. A switch below the comments turns it off.`,
      confirmLabel: t`Allow`,
      icon: 'agree',
      because: 'access',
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
        showToast({ title: t`It was not merged`, message: whyNotDone(done), tone: 'error' });
      } else {
        showToast({ title: t`#${number} is merged into ${revealHidden(pull.base)}` });
      }
    },
    onError: (error) => showFailure(t`The merge is not confirmed`, error),
    onSettled: lookAgain,
  });
  const askAndMerge = async () => {
    if (!(await askFirst())) return;
    const sure = await confirm({
      title: t`Merge #${number} into ${revealHidden(pull.base)}?`,
      message: mergeText(pull, nameOf(nodeId)),
      confirmLabel: t`Merge`,
      icon: 'merge',
      because: 'outside',
    });
    if (sure) mutate();
  };
  return { askAndMerge, isPending };
}

export function useMergeWhenReady(place: PullPlace, pull: LoadedPullRequest) {
  const { api } = useHub();
  const { nameOf } = useComputers();
  const { projectId, number, nodeId, directory } = place;
  const { askFirst } = useGitHubChanges(place, pull.mayChange);
  const lookAgain = useLookAgain(place);
  const params = { path: { projectId, number } };
  const { mutate, isPending } = useSingleMutation({
    mutationKey: agentKeys.mergeWhenReady(projectId, number),
    mutationFn: async (on: boolean): Promise<AgentPullRequestDone> => {
      if (on) {
        return unwrap(
          api.PUT('/agent-projects/{projectId}/pull-requests/{number}/merge-when-ready', {
            params,
            body: { nodeId, directory, head: pull.head, method: pull.merge.method ?? 'merge' },
          }),
        );
      }
      await api.DELETE('/agent-projects/{projectId}/pull-requests/{number}/merge-when-ready', {
        params,
      });
      return {};
    },
    onSuccess: (done) => {
      if (!done.hindrance) return;
      showToast({ title: t`It was not turned on`, message: whyNotDone(done), tone: 'error' });
    },
    onError: (error, on) => showFailure(on ? t`It was not turned on` : t`It is still on`, error),
    onSettled: lookAgain,
  });
  const turn = async (on: boolean) => {
    if (on) {
      if (!(await askFirst())) return;
      const sure = await confirm({
        title: t`Merge #${number} when it is ready?`,
        message: whenReadyText(pull, nameOf(nodeId)),
        confirmLabel: t`Turn on`,
        icon: 'merge',
        because: 'outside',
      });
      if (!sure) return;
    }
    mutate(on);
  };
  return { turn, isPending };
}

export function useComment(place: PullPlace) {
  const { api } = useHub();
  const { projectId, number, nodeId, directory } = place;
  const lookAgain = useLookAgain(place);
  return useSingleMutation({
    mutationKey: agentKeys.commentOnPull(projectId, number),
    mutationFn: (text: string) =>
      api.POST('/agent-projects/{projectId}/pull-requests/{number}/comments', {
        params: { path: { projectId, number } },
        body: { nodeId, directory, text },
      }),
    onSettled: lookAgain,
  });
}
