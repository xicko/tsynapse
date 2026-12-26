import { ApiError, type FileArrival, type PageFileArrival } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { fileKeys } from '../keys';

export function useArrivals() {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions<FileArrival>({
      queryKey: fileKeys.arrivals,
      fetchPage: async (cursor, signal): Promise<PageFileArrival> => {
        try {
          return await unwrap(api.GET('/file-arrivals', { params: { query: { cursor } }, signal }));
        } catch (error) {
          if (error instanceof ApiError && error.status === 404) return { items: [] };
          throw error;
        }
      },
    }),
  );
}

export function useClearArrivals() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => api.DELETE('/file-arrivals'),
    onSettled: () => queryClient.invalidateQueries({ queryKey: fileKeys.arrivals }),
  });
}
