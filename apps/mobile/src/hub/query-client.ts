import { QueryClient } from '@tanstack/react-query';

import { isLoopback } from './address';
import { isWorthRetrying } from './failure';

const maxRetries = 2;

export function createQueryClient(hubUrl: string): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        networkMode: isLoopback(hubUrl) ? 'always' : 'online',
        staleTime: 30_000,
        retry: (failures, error) => failures < maxRetries && isWorthRetrying(error),
      },
      mutations: { networkMode: 'always', retry: false },
    },
  });
}
