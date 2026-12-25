import type { AgentSession } from '@tsynapse/api';

export type SuggestionPlace = {
  readonly nodeId: string;
  readonly provider: string;
  readonly directory: string;
  readonly sessionId?: string;
};

export const placeOf = ({ id, nodeId, provider, directory }: AgentSession): SuggestionPlace => ({
  nodeId,
  provider,
  directory,
  sessionId: id,
});

export const keyOfPlace = ({ nodeId, provider, directory, sessionId }: SuggestionPlace) =>
  sessionId === undefined ? ['new', nodeId, provider, directory] : [sessionId];
