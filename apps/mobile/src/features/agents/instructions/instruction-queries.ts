import type { AgentInstructionFile, Api, SaveAgentInstructionsInputBody } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const saveLimit = 20_000;

export type InstructionsPlace = {
  readonly nodeId: string;
  readonly directory: string | undefined;
};

const instructionsOptions = (api: Api, { nodeId, directory }: InstructionsPlace) =>
  queryOptions({
    queryKey: agentKeys.instructionsOf(nodeId, directory),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-instructions', {
          params: { query: { nodeId, ...(directory ? { directory } : {}) } },
          signal,
        }),
      ),
  });

export function useInstructions(place: InstructionsPlace) {
  const { api } = useHub();
  return useQuery(instructionsOptions(api, place));
}

export function useReadAgain(place: InstructionsPlace) {
  const { api, queryClient } = useHub();
  return async ({ name, personal }: AgentInstructionFile) => {
    const { items } = await queryClient.query({
      ...instructionsOptions(api, place),
      staleTime: 0,
    });
    return items.find((file) => file.name === name && file.personal === personal);
  };
}

export function useSaveInstructions() {
  const { api, queryClient } = useHub();
  return useMutation({
    mutationFn: (body: SaveAgentInstructionsInputBody) =>
      api.PUT('/agent-instructions', { body, fetch: hubFetchWithin(saveLimit) }),
    onSuccess: (_, { nodeId }) =>
      queryClient.invalidateQueries({ queryKey: agentKeys.instructionsOn(nodeId) }),
  });
}
