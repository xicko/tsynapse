import type { QueryClient } from '@tanstack/react-query';

export function forgetSavedQueries(): void {}

export function restoreQueries(_queryClient: QueryClient, _hubUrl: string): void {}

export function keepSaving(_queryClient: QueryClient): () => void {
  return () => undefined;
}
