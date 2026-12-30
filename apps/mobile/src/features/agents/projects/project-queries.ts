import { t } from '@lingui/core/macro';
import type {
  AgentApproval,
  Api,
  ChangeProjectInputBody,
  MakeProjectInputBody,
} from '@tsynapse/api';
import { queryOptions, useInfiniteQuery, useQuery, useQueryClient } from '@tanstack/react-query';

import { revealHidden } from '@/components/plain-text';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { allPages } from '../all-pages';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const pageSize = 100;
const checkInterval = 15_000;

const projectListOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.projectList,
    queryFn: ({ signal }) =>
      allPages((cursor) =>
        unwrap(
          api.GET('/agent-projects', { params: { query: { limit: pageSize, cursor } }, signal }),
        ),
      ).catch((error: unknown) => {
        if (isMissing(error)) return null;
        throw error;
      }),
  });

const projectOptions = (api: Api, projectId: string) =>
  queryOptions({
    queryKey: agentKeys.project(projectId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-projects/{projectId}', { params: { path: { projectId } }, signal })),
  });

export function useProjects() {
  const { api } = useHub();
  return useQuery({
    ...projectListOptions(api),
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useHiddenProjects(enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.hiddenProjects,
    queryFn: ({ signal }) =>
      allPages((cursor) =>
        unwrap(
          api.GET('/agent-projects', {
            params: { query: { limit: pageSize, hidden: true, cursor } },
            signal,
          }),
        ),
      ),
    enabled,
  });
}

export function useProject(projectId: string | undefined) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    ...projectOptions(api, projectId ?? ''),
    initialData: () =>
      queryClient
        .getQueryData(projectListOptions(api).queryKey)
        ?.find(({ id }) => id === projectId),
    initialDataUpdatedAt: 0,
    enabled: projectId !== undefined,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useAskingWorker({ projectId, role }: AgentApproval): readonly string[] {
  const { data: project } = useProject(role === 'worker' ? projectId : undefined);
  if (role !== 'worker') return [];
  return [project ? t`Worker of ${revealHidden(project.name)}` : t`Worker`];
}

export function useProjectSessions(projectId: string, enabled = true) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.projectSessions(projectId),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-sessions', {
            params: { query: { projectId, order: 'updated', limit: pageSize, cursor } },
            signal,
          }),
        ),
    }),
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useChangeProject(projectId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.changeProject(projectId),
    mutationFn: (body: ChangeProjectInputBody) =>
      unwrap(api.PATCH('/agent-projects/{projectId}', { params: { path: { projectId } }, body })),
    onSuccess: (project) =>
      queryClient.setQueryData(projectOptions(api, projectId).queryKey, project),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.openSessions });
    },
  });
}

export function useMakeProject() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.makeProject,
    mutationFn: (body: MakeProjectInputBody) => unwrap(api.POST('/agent-projects', { body })),
    onSettled: (_made, _error, { nodeId }) => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.folders(nodeId) });
    },
  });
}

export function useJoinProject(projectId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.joinProject(projectId),
    mutationFn: (into: string) =>
      unwrap(
        api.POST('/agent-projects/{projectId}/merge', {
          params: { path: { projectId } },
          body: { into },
        }),
      ),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.openSessions });
    },
  });
}
