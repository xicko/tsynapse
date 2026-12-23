import { create } from 'zustand';

import { storage } from '@/storage/storage';

const prefix = 'draft/';
const keptFor = 30 * 24 * 60 * 60 * 1_000;
const mostDrafts = 50;

type Draft = { readonly text: string; readonly typedAt: number };
type Drafts = Readonly<Record<string, string>>;

type DraftState = {
  readonly texts: Drafts;
  readonly write: (name: string, text: string) => void;
  readonly forget: (name: string) => void;
};

function isDraft(value: unknown): value is Draft {
  return (
    typeof value === 'object' &&
    value !== null &&
    'text' in value &&
    typeof value.text === 'string' &&
    'typedAt' in value &&
    typeof value.typedAt === 'number'
  );
}

function read(key: string): Draft | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    return isDraft(value) && Date.now() - value.typedAt < keptFor ? value : undefined;
  } catch {
    return undefined;
  }
}

export function savedDrafts(): Drafts {
  const keys = storage.getAllKeys().filter((key) => key.startsWith(prefix));
  const kept = keys
    .flatMap((key) => {
      const draft = read(key);
      return draft ? [{ key, ...draft }] : [];
    })
    .sort((one, other) => other.typedAt - one.typedAt)
    .slice(0, mostDrafts);
  const keptKeys = new Set(kept.map(({ key }) => key));
  for (const key of keys) if (!keptKeys.has(key)) storage.delete(key);
  return Object.fromEntries(kept.map(({ key, text }) => [key.slice(prefix.length), text]));
}

export const useDraftStore = create<DraftState>((set) => ({
  texts: savedDrafts(),
  write: (name, text) => {
    const draft: Draft = { text, typedAt: Date.now() };
    storage.set(prefix + name, JSON.stringify(draft));
    set(({ texts }) => ({ texts: { ...texts, [name]: text } }));
  },
  forget: (name) => {
    storage.delete(prefix + name);
    set(({ texts: { [name]: _, ...texts } }) => ({ texts }));
  },
}));
