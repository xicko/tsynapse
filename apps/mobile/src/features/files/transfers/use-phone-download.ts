import { useMutation } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';

import type { StoredEntry } from '../file-entries';
import { fetchGroupFiles } from '../files-queries';
import { useTransferEngine } from './use-transfers';

export function usePhoneDownload() {
  const { api } = useHub();
  const engine = useTransferEngine();
  return useMutation({
    mutationFn: async (entries: readonly StoredEntry[]) => {
      for (const entry of entries) {
        if ('file' in entry) {
          engine.download([entry.file]);
          continue;
        }
        const { id: key, name } = entry.group;
        const files = await fetchGroupFiles(api, key);
        const sizeBytes = files.reduce((sum, file) => sum + file.sizeBytes, 0);
        engine.download(files, { key, name, count: files.length, sizeBytes });
      }
    },
  });
}
