import { ApiError, type Api } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const deleteLimit = 20_000;
const goneAlready = 404;

export type ProjectPlace = { readonly nodeId: string; readonly directory: string };

const notesOptions = (api: Api, { nodeId, directory }: ProjectPlace) =>
  queryOptions({
    queryKey: agentKeys.notesOf(nodeId, directory),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-notes', { params: { query: { nodeId, directory } }, signal })),
  });

export function useAgentNotes(place: ProjectPlace) {
  const { api } = useHub();
  return useQuery(notesOptions(api, place));
}

export function useAgentNote({ nodeId, directory }: ProjectPlace, name: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.noteOf(nodeId, directory, name),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-notes/{name}', {
          params: { path: { name }, query: { nodeId, directory } },
          signal,
        }),
      ),
  });
}

export function useDeleteAgentNote({ nodeId, directory }: ProjectPlace, name: string) {
  const { api, queryClient } = useHub();
  const { queryKey: list } = notesOptions(api, { nodeId, directory });
  return useMutation({
    mutationFn: async (version: string) => {
      try {
        await api.DELETE('/agent-notes/{name}', {
          params: { path: { name }, query: { nodeId, directory, version } },
          fetch: hubFetchWithin(deleteLimit),
        });
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== goneAlready) throw error;
      }
    },
    onSuccess: () =>
      queryClient.setQueryData(
        list,
        (before) =>
          before && { ...before, items: before.items.filter((note) => note.name !== name) },
      ),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: list }),
        queryClient.invalidateQueries({ queryKey: agentKeys.noteOf(nodeId, directory, name) }),
      ]),
  });
}
