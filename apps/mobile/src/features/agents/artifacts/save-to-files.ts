import { t } from '@lingui/core/macro';
import type { SaveArtifactInputBody, SavedArtifact } from '@tsynapse/api';
import { FolderInput } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { groupEntryId } from '@/features/files/file-entries';
import { fileKeys } from '@/features/files/keys';
import { openEntry } from '@/features/files/use-entry-menu';
import { useHub } from '@/hub/hub-session';
import { explainOlderHub } from '@/hub/older-hub';
import { unwrap } from '@/hub/unwrap';
import { openOnTab } from '@/navigation/places';

import { agentKeys } from '../keys';

import { wordsFor } from './saved-words';

export const saveToFiles = { label: t`Save to Files`, icon: FolderInput } as const;

const quietFor = 800;

type Wanted = SaveArtifactInputBody | { readonly sessionId: string };

const saveOne = (api: ReturnType<typeof useHub>['api'], wanted: Wanted) =>
  'sessionId' in wanted
    ? api.POST('/agent-sessions/{sessionId}/export', { params: { path: wanted } })
    : api.POST('/agent-artifacts/files', { body: wanted });

function openSaved(saved: readonly SavedArtifact[]): void {
  const [first] = saved;
  const only = saved.length === 1 ? first : undefined;
  if (only?.groupId) openEntry(groupEntryId(only.groupId));
  else if (only?.fileId) openEntry(only.fileId);
  else openOnTab({ pathname: '/storage', params: { tab: 'files' } });
}

export function useSaveToFiles() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutateAsync, isPending } = useMutation({
    mutationKey: agentKeys.saveArtifacts,
    mutationFn: async (wanted: readonly Wanted[]) => {
      const saved: SavedArtifact[] = [];
      const problems: unknown[] = [];
      for (const one of wanted) {
        await unwrap(saveOne(api, one))
          .catch(explainOlderHub)
          .then(
            (kept) => saved.push(kept),
            (problem: unknown) => problems.push(problem),
          );
      }
      return { saved, problems };
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: fileKeys.lists }),
  });
  const save = async (wanted: readonly Wanted[], onLeave?: () => void) => {
    const late = setTimeout(
      () => showToast({ title: t`Saving to Files…`, tone: 'info' }),
      quietFor,
    );
    const outcome = await mutateAsync(wanted).finally(() => clearTimeout(late));
    showToast({
      ...wordsFor(outcome),
      ...(outcome.saved.length > 0
        ? {
            action: {
              label: t`Open`,
              onPress: () => {
                onLeave?.();
                openSaved(outcome.saved);
              },
            },
          }
        : {}),
    });
  };
  return { save, isPending };
}
