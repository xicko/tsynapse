import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage } from '@/storage/storage';

import { isSamePlace, type LinePlace } from '../sessions/steps/numbered-lines';

const prefix = 'change-comments/';
const keptFor = 30 * 24 * 60 * 60 * 1_000;

export type LineComment = LinePlace & {
  readonly path: string;
  readonly content: string;
  readonly note: string;
  readonly view?: string | undefined;
};

type Comments = Readonly<Record<string, readonly LineComment[]>>;

type CommentState = {
  readonly bySession: Comments;
  readonly keep: (session: string, comments: readonly LineComment[]) => void;
};

function isComment(value: unknown): value is LineComment {
  if (typeof value !== 'object' || value === null) return false;
  const { path, side, line, content, note, view } = value as Partial<Record<string, unknown>>;
  return (
    [path, content, note].every((text) => typeof text === 'string') &&
    (side === 'new' || side === 'old') &&
    typeof line === 'number' &&
    ['undefined', 'string'].includes(typeof view)
  );
}

function read(key: string): readonly LineComment[] | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    if (typeof value !== 'object' || value === null) return undefined;
    const { comments, changedAt } = value as Partial<Record<string, unknown>>;
    if (typeof changedAt !== 'number' || Date.now() - changedAt > keptFor) return undefined;
    return Array.isArray(comments) && comments.every(isComment) ? comments : undefined;
  } catch {
    return undefined;
  }
}

export function savedComments(): Comments {
  const found: Record<string, readonly LineComment[]> = {};
  for (const key of storage.getAllKeys().filter((name) => name.startsWith(prefix))) {
    const comments = read(key);
    if (comments) found[key.slice(prefix.length)] = comments;
    else storage.delete(key);
  }
  return found;
}

export const useCommentStore = create<CommentState>((set) => ({
  bySession: savedComments(),
  keep: (session, comments) => {
    if (comments.length > 0) {
      storage.set(prefix + session, JSON.stringify({ comments, changedAt: Date.now() }));
    } else {
      storage.delete(prefix + session);
    }
    set(({ bySession: { [session]: _, ...others } }) => ({
      bySession: comments.length > 0 ? { ...others, [session]: comments } : others,
    }));
  },
}));

readAgainWhenHubMoves(() => useCommentStore.setState({ bySession: savedComments() }));

type FileLine = LinePlace & Pick<LineComment, 'path' | 'view'>;

export function isSameLine(one: FileLine, other: FileLine) {
  return one.path === other.path && one.view === other.view && isSamePlace(one, other);
}

export const hasComments = (session: string) =>
  useCommentStore.getState().bySession[session] !== undefined;
