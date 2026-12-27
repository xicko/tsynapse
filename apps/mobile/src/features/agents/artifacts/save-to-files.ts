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
    mutationFn: async (wanted: readonly SaveArtifactInputBody[]) => {
      const saved: SavedArtifact[] = [];
      const problems: unknown[] = [];
      for (const body of wanted) {
        await unwrap(api.POST('/agent-artifacts/files', { body }))
          .catch(explainOlderHub)
          .then(
            (one) => saved.push(one),
            (problem: unknown) => problems.push(problem),
          );
      }
      return { saved, problems };
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: fileKeys.lists }),
  });
  const save = async (wanted: readonly SaveArtifactInputBody[], onLeave?: () => void) => {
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
