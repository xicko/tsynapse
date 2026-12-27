import { hashKey, type Query, type QueryClient, type QueryKey } from '@tanstack/react-query';
import { Paths } from 'expo-file-system';
import { AppState } from 'react-native';
import { MMKV } from 'react-native-mmkv';

import { hasObstacle, isPaged } from './answers';
import { isOpenedOne, keptQueries, type SavedAnswer } from './kept-queries';
import { ownContract } from './own-contract';

const keptFor = 7 * 24 * 60 * 60 * 1_000;
const pauseBeforeWriting = 15_000;
const hubKey = 'hub';
const openedKey = 'opened';
const mostOpened = 20;

const store = new MMKV({
  id: 'last-lists',
  path: `${Paths.cache.uri.replace(/^file:\/\//, '').replace(/\/$/, '')}/last-lists`,
});

type Saved = SavedAnswer & { readonly contract: string | undefined };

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
  if (query?.state.data === undefined || hasObstacle(query.state.data)) return;
  const { data, dataUpdatedAt } = query.state;
  const saved: Saved = {
    contract: ownContract(),
    updatedAt: dataUpdatedAt,
    data: firstPageOf(data),
  };
  store.set(query.queryHash, JSON.stringify(saved));
  if (isOpenedOne(query.queryKey)) dropAllBut(query.queryHash);
}

function dropAllBut(newest: string): void {
  const opened = (store.getString(openedKey) ?? '').split('\n').filter((hash) => hash !== newest);
  const kept = [newest, ...opened.filter(Boolean)];
  for (const hash of kept.splice(mostOpened)) store.delete(hash);
  store.set(openedKey, kept.join('\n'));
}

export function savedAnswer(queryKey: QueryKey): SavedAnswer | undefined {
  return read(hashKey(queryKey));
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
    const isOpened = isOpenedOne(queries.get(queryHash)?.queryKey ?? []);
    if (!isOpened && !keptQueries.has(queryHash)) return;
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
