import type { HubSession } from '@/hub/hub-session';
import { pictureFetch } from '@/hub/picture-request';

export async function loadPicture(
  api: HubSession['api'],
  clipId: string,
  signal: AbortSignal | null = null,
): Promise<ArrayBuffer> {
  const { data = new ArrayBuffer(0) } = await api.GET('/clips/{clipId}/picture', {
    params: { path: { clipId }, query: { copying: true } },
    parseAs: 'arrayBuffer',
    fetch: pictureFetch,
    signal,
  });
  return data;
}
