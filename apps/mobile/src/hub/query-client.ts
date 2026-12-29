import { QueryClient } from '@tanstack/react-query';
import { Platform } from 'react-native';

import { isLoopback } from './address';
import { isWorthRetrying } from './failure';

const maxRetries = 2;

export const triesAgain = (failures: number, error: unknown): boolean =>
  failures < maxRetries && isWorthRetrying(error);

export function createQueryClient(hubUrl: string): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        networkMode: isLoopback(hubUrl) ? 'always' : 'online',
        staleTime: 30_000,
        refetchOnWindowFocus: Platform.OS === 'web',
        retry: triesAgain,
      },
      mutations: { networkMode: 'always', retry: false },
    },
  });
}
