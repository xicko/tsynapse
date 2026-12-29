import type { AgentSession } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';
import { getSheetStack } from '@tsynapse/ui/sheets';

import { agentKeys } from '@/features/agents/keys';
import { useRecordingStore } from '@/features/agents/voice/recording-store';
import { remoteKeys } from '@/features/remote/keys';

import { hasUnfinishedWork } from '../unfinished-work';

const writing: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working']);

function showsWritingAgent(queryClient: QueryClient): boolean {
  const shown = queryClient
    .getQueryCache()
    .findAll({ queryKey: agentKeys.session('').slice(0, -1), type: 'active' });
  return shown.some(({ state }) => {
    const session = state.data as Partial<AgentSession> | undefined;
    return session?.state !== undefined && writing.has(session.state);
  });
}

function holdsCommands(queryClient: QueryClient): boolean {
  const cache = queryClient.getMutationCache();
  return cache.findAll({ mutationKey: remoteKeys.commands }).length > 0;
}

const isRecording = (): boolean => Object.keys(useRecordingStore.getState().doing).length > 0;

export function needsPage(queryClient: QueryClient): boolean {
  return (
    hasUnfinishedWork() ||
    getSheetStack().length > 0 ||
    queryClient.isMutating() > 0 ||
    holdsCommands(queryClient) ||
    isRecording() ||
    showsWritingAgent(queryClient)
  );
}
