import {
  hydrate,
  type MutationKey,
  type MutationScope,
  type QueryClient,
} from '@tanstack/react-query';

import { storage } from '@/storage/storage';

import { isKept } from './use-pending-changes';

const prefix = 'waiting-change/';
const keptFor = 7 * 24 * 60 * 60 * 1_000;

type SavedChange = {
  readonly hubUrl: string;
  readonly mutationKey: MutationKey;
  readonly scope?: MutationScope | undefined;
  readonly variables: unknown;
  readonly submittedAt: number;
};

function isSavedChange(value: unknown): value is SavedChange {
  if (typeof value !== 'object' || value === null) return false;
  const { hubUrl, mutationKey, submittedAt } = value as Partial<Record<string, unknown>>;
  return (
    typeof hubUrl === 'string' &&
    Array.isArray(mutationKey) &&
    typeof submittedAt === 'number' &&
    Date.now() - submittedAt < keptFor
  );
}

function read(key: string): SavedChange | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    return isSavedChange(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

type SomeMutation = {
  readonly mutationId: number;
  readonly state: { readonly variables: unknown; readonly submittedAt: number };
  readonly options: {
    readonly mutationKey?: MutationKey | undefined;
    readonly scope?: MutationScope | undefined;
  };
};

function keyFor({ state, mutationId }: SomeMutation): string {
  return `${prefix}${state.submittedAt.toString(36)}-${mutationId}`;
}

function save(hubUrl: string, mutation: SomeMutation): void {
  const { mutationKey, scope } = mutation.options;
  if (!mutationKey) return;
  const { variables, submittedAt } = mutation.state;
  const change: SavedChange = { hubUrl, mutationKey, scope, variables, submittedAt };
  storage.set(keyFor(mutation), JSON.stringify(change));
}

function toMutation({ mutationKey, scope, variables, submittedAt }: SavedChange) {
  return {
    mutationKey,
    ...(scope && { scope }),
    meta: { waitsForHub: true },
    state: {
      context: undefined,
      data: undefined,
      error: null,
      failureCount: 0,
      failureReason: null,
      isPaused: true,
      status: 'pending' as const,
      variables,
      submittedAt,
    },
  };
}

export function restoreChanges(queryClient: QueryClient, hubUrl: string): void {
  const changes: SavedChange[] = [];
  const outdated = new Set<string>();
  for (const key of storage.getAllKeys()) {
    if (!key.startsWith(prefix)) continue;
    const change = read(key);
    if (change && change.hubUrl !== hubUrl) continue;
    outdated.add(key);
    if (change) changes.push(change);
  }
  changes.sort((one, other) => one.submittedAt - other.submittedAt);
  hydrate(queryClient, { mutations: changes.map(toMutation), queries: [] });
  for (const mutation of queryClient.getMutationCache().getAll()) {
    if (!isKept(mutation)) continue;
    save(hubUrl, mutation);
    outdated.delete(keyFor(mutation));
  }
  for (const key of outdated) storage.delete(key);
}

export function forgetChange(
  queryClient: QueryClient,
  mutationKey: MutationKey,
  isIt: (variables: unknown) => boolean,
): boolean {
  const cache = queryClient.getMutationCache();
  const change = cache.find({
    mutationKey,
    predicate: (mutation) => isKept(mutation) && isIt(mutation.state.variables),
  });
  if (!change) return false;
  storage.delete(keyFor(change));
  cache.remove(change);
  void queryClient.resumePausedMutations();
  return true;
}

export function keepChanges(queryClient: QueryClient, hubUrl: string): () => void {
  return queryClient.getMutationCache().subscribe((event) => {
    if (event.type !== 'updated' || event.mutation.meta?.waitsForHub !== true) return;
    const { type } = event.action;
    if (type === 'pending') save(hubUrl, event.mutation);
    if (type === 'success' || type === 'error') storage.delete(keyFor(event.mutation));
  });
}
