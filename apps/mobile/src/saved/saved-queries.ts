import type { Query, QueryClient } from '@tanstack/react-query';
import { Paths } from 'expo-file-system';
import { AppState } from 'react-native';
import { MMKV } from 'react-native-mmkv';

import { keptQueries } from './kept-queries';
import { ownContract } from './own-contract';

const keptFor = 7 * 24 * 60 * 60 * 1_000;
const pauseBeforeWriting = 1_000;
const hubKey = 'hub';

const store = new MMKV({
  id: 'last-lists',
  path: `${Paths.cache.uri.replace(/^file:\/\//, '').replace(/\/$/, '')}/last-lists`,
});

type Saved = {
  readonly contract: string | undefined;
  readonly updatedAt: number;
  readonly data: unknown;
};

type Paged = { readonly pages: readonly unknown[]; readonly pageParams?: readonly unknown[] };

const isPaged = (data: unknown): data is Paged =>
  typeof data === 'object' && data !== null && 'pages' in data && Array.isArray(data.pages);

function firstPageOf(data: unknown): unknown {
  if (!isPaged(data)) return data;
  const pages = data.pages.slice(0, 1);
  return data.pageParams ? { pages, pageParams: [undefined] } : { pages };
}

function isSaved(value: unknown): value is Saved {
  return (
    typeof value === 'object' &&
    value !== null &&
    'contract' in value &&
    value.contract === ownContract() &&
    'updatedAt' in value &&
    typeof value.updatedAt === 'number' &&
    Date.now() - value.updatedAt < keptFor &&
    'data' in value
  );
}

function read(hash: string): Saved | undefined {
  try {
    const value: unknown = JSON.parse(store.getString(hash) ?? 'null');
    return isSaved(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

function write(query: Query | undefined): void {
  if (query?.state.data === undefined) return;
  const { data, dataUpdatedAt } = query.state;
  const saved: Saved = {
    contract: ownContract(),
    updatedAt: dataUpdatedAt,
    data: firstPageOf(data),
  };
  store.set(query.queryHash, JSON.stringify(saved));
}

export function forgetSavedQueries(): void {
  store.clearAll();
}

export function restoreQueries(queryClient: QueryClient, hubUrl: string): void {
  if (store.getString(hubKey) !== hubUrl) {
    store.clearAll();
    store.set(hubKey, hubUrl);
    return;
  }
  for (const [hash, queryKey] of keptQueries) {
    const saved = read(hash);
    if (!saved) {
      store.delete(hash);
      continue;
    }
    const options = queryClient.defaultQueryOptions({ queryKey, gcTime: Infinity });
    const query = queryClient.getQueryCache().build(queryClient, options);
    query.setData(firstPageOf(saved.data), { updatedAt: saved.updatedAt, manual: true });
  }
}

export function keepSaving(queryClient: QueryClient): () => void {
  const queries = queryClient.getQueryCache();
  const changed = new Set<string>();
  let timer: ReturnType<typeof setTimeout> | undefined;

  const flush = () => {
    clearTimeout(timer);
    timer = undefined;
    for (const hash of changed) write(queries.get(hash));
    changed.clear();
  };
  const unsubscribe = queries.subscribe((event) => {
    if (event.type !== 'updated' || event.action.type !== 'success') return;
    const { queryHash } = event.query;
    if (!keptQueries.has(queryHash)) return;
    changed.add(queryHash);
    timer ??= setTimeout(flush, pauseBeforeWriting);
  });
  const appState = AppState.addEventListener('change', (state) => {
    if (state !== 'active') flush();
  });

  return () => {
    clearTimeout(timer);
    unsubscribe();
    appState.remove();
  };
}
