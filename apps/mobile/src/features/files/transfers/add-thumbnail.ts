import type { Api } from '@tsynapse/api';

import type { UploadSource } from '../on-device/types';

export async function addThumbnail(
  api: Api,
  fileId: string,
  { thumbnail }: UploadSource,
  signal: AbortSignal,
): Promise<void> {
  const picture = await thumbnail?.();
  if (!picture || signal.aborted) return;
  try {
    await api.PUT('/files/{fileId}/thumbnail', {
      params: { path: { fileId } },
      headers: { 'Content-Type': 'image/jpeg' },
      body: '',
      bodySerializer: () => picture,
      signal,
    });
  } catch {
    return;
  }
}
