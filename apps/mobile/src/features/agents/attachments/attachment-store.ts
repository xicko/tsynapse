import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage } from '@/storage/storage';

import type { Attached, Progress } from './attachment';

const prefix = 'attached/';
const keptFor = 30 * 24 * 60 * 60 * 1_000;

type Drafts = Readonly<Record<string, readonly Attached[]>>;
type Saved = { readonly items: readonly Attached[]; readonly changedAt: number };

type AttachmentState = {
  readonly byDraft: Drafts;
  readonly doing: Readonly<Record<string, Progress>>;
  readonly keep: (draft: string, items: readonly Attached[]) => void;
  readonly change: (draft: string, key: string, fields: Partial<Attached>) => void;
  readonly forget: (draft: string) => void;
  readonly tell: (key: string, progress: Progress) => void;
  readonly settle: (key: string) => void;
};

function isAttached(value: unknown): value is Attached {
  if (typeof value !== 'object' || value === null) return false;
  const { key, name, mediaType, sizeBytes, id } = value as Partial<Record<string, unknown>>;
  return (
    [key, name, mediaType, id ?? ''].every((text) => typeof text === 'string') &&
    typeof sizeBytes === 'number'
  );
}

function isSaved(value: unknown): value is Saved {
  if (typeof value !== 'object' || value === null) return false;
  const { items, changedAt } = value as Partial<Record<string, unknown>>;
  return Array.isArray(items) && items.every(isAttached) && typeof changedAt === 'number';
}

function read(key: string): readonly Attached[] | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    return isSaved(value) && Date.now() - value.changedAt < keptFor ? value.items : undefined;
  } catch {
    return undefined;
  }
}

export function savedAttachments(): Drafts {
  const found: Record<string, readonly Attached[]> = {};
  for (const key of storage.getAllKeys().filter((name) => name.startsWith(prefix))) {
    const items = read(key);
    if (items) found[key.slice(prefix.length)] = items;
    else storage.delete(key);
  }
  return found;
}

export const useAttachmentStore = create<AttachmentState>((set, get) => ({
  byDraft: savedAttachments(),
  doing: {},
  keep: (draft, items) => {
    const saved: Saved = { items, changedAt: Date.now() };
    storage.set(prefix + draft, JSON.stringify(saved));
    set(({ byDraft }) => ({ byDraft: { ...byDraft, [draft]: items } }));
  },
  change: (draft, key, fields) => {
    const { byDraft, keep } = get();
    const items = byDraft[draft];
    if (!items) return;
    keep(
      draft,
      items.map((item) => (item.key === key ? { ...item, ...fields } : item)),
    );
  },
  forget: (draft) => {
    storage.delete(prefix + draft);
    set(({ byDraft: { [draft]: _, ...byDraft } }) => ({ byDraft }));
  },
  tell: (key, progress) => set(({ doing }) => ({ doing: { ...doing, [key]: progress } })),
  settle: (key) => set(({ doing: { [key]: _, ...doing } }) => ({ doing })),
}));

readAgainWhenHubMoves(() => useAttachmentStore.setState({ byDraft: savedAttachments() }));

export const isUnderWay = ({ doing }: Pick<AttachmentState, 'doing'>): boolean =>
  Object.values(doing).some((progress) => progress.name !== 'failed' || progress.again);
