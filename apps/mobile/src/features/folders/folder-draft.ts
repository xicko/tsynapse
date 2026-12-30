import type { Folder, FolderCheck, FolderPlace } from '@tsynapse/api';

import { hasFiles, type Helper } from './folder-text';

const usualName = 'Personal';

export const fewestAtFirst = 2;
export const longestName = 100;
export const longestPath = 500;

export type FolderToSync = {
  readonly nodeId: string;
  readonly path: string;
  readonly name: string;
};

export type FolderDraft = {
  readonly name: string;
  readonly chosen: readonly string[];
  readonly places: Readonly<Record<string, string>>;
};

export function draftFor(
  folder: Folder | undefined,
  folders: readonly Folder[],
  helpers: readonly Helper[],
  from?: FolderToSync,
): FolderDraft {
  if (folder) {
    return { name: folder.name, chosen: folder.computers.map(({ nodeId }) => nodeId), places: {} };
  }
  const wanted = from?.name.slice(0, longestName) ?? usualName;
  const isTaken = folders.some(({ name }) => name.toLowerCase() === wanted.toLowerCase());
  const ready = helpers.filter(({ obstacle }) => obstacle === undefined);
  return {
    name: isTaken ? '' : wanted,
    chosen: ready.map(({ node }) => node.id),
    places: from ? { [from.nodeId]: from.path } : {},
  };
}

export function heldAs(
  folders: readonly Folder[] | undefined,
  { nodeId, path }: FolderToSync,
): Folder | undefined {
  return folders?.find(({ computers }) =>
    computers.some((held) => held.nodeId === nodeId && held.path === path),
  );
}

export function joiningOf(
  { chosen, places }: FolderDraft,
  folder: Folder | undefined,
): readonly FolderPlace[] {
  return chosen
    .filter((nodeId) => !folder?.computers.some((held) => held.nodeId === nodeId))
    .map((nodeId) => {
      const path = places[nodeId]?.trim();
      return path ? { nodeId, path } : { nodeId };
    });
}

export function stayingOf(
  { chosen }: FolderDraft,
  folder: Folder | undefined,
): readonly FolderPlace[] {
  const held = folder?.computers ?? [];
  return held
    .filter(({ nodeId }) => chosen.includes(nodeId))
    .map(({ nodeId, path }) => ({ nodeId, path }));
}

export function comingTogether(
  checks: readonly FolderCheck[],
  staying: readonly FolderPlace[],
): readonly FolderCheck[] {
  const full = checks.filter(hasFiles);
  return full.length > 1 || staying.length > 0 ? full : [];
}
