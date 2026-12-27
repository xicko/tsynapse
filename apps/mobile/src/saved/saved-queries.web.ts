import type { QueryClient, QueryKey } from '@tanstack/react-query';

import type { SavedAnswer } from './kept-queries';

export function forgetSavedQueries(): void {}

export function savedAnswer(_queryKey: QueryKey): SavedAnswer | undefined {
  return undefined;
}

export function restoreQueries(_queryClient: QueryClient, _hubUrl: string): void {}

export function keepSaving(_queryClient: QueryClient): () => void {
  return () => undefined;
}
