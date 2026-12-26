import { useQueryClient } from '@tanstack/react-query';

import { encodeBase64 } from '@/features/terminals/connection/bytes';
import { useHub } from '@/hub/hub-session';

import { fileKeys } from '../../keys';

const triesAgain = 3;

export function useParts(fileId: string): (begin: number, end: number) => Promise<string> {
  const { api } = useHub();
  const queries = useQueryClient();
  return (begin, end) =>
    queries.query({
      queryKey: fileKeys.part(fileId, begin, end),
      gcTime: 0,
      staleTime: 0,
      retry: triesAgain,
      queryFn: async ({ signal }) => {
        const { data } = await api.GET('/files/{fileId}/view', {
          params: { path: { fileId }, header: { Range: `bytes=${begin}-${end - 1}` } },
          parseAs: 'arrayBuffer',
          signal,
        });
        if (data?.byteLength !== end - begin) throw new Error('The hub sent another part');
        return encodeBase64(new Uint8Array(data));
      },
    });
}
