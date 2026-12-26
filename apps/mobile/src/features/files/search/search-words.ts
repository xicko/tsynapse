import type { FileSearch, FoundFile } from '@tsynapse/api';

import { revealHidden } from '@/features/agents/text/plain-text';
import { formatBytes } from '@/features/files/file-facts';
import { computerTooOld } from '@/hub/needs-update';
import { shortTime } from '@/time/format-time';

const mostFound = 100;

const places: Readonly<Record<NonNullable<FileSearch['source']>, string | undefined>> = {
  spotlight: undefined,
  windows_search: 'Only the folders that Windows indexes were searched.',
  locate: 'The list of files there is renewed once a day, so the newest can be missing.',
  walk: 'Only the home folder was searched.',
};

type Answer = Pick<FileSearch, 'source' | 'complete' | 'outdated'> & {
  readonly items: readonly unknown[];
};

export function howItWasSearched({ source, complete, outdated, items }: Answer) {
  if (outdated) return computerTooOld;
  const found = source && places[source];
  if (complete) return found;
  if (items.length >= mostFound) {
    return `These are the best ${mostFound}. Type more of the name to find others.`;
  }
  if (source === 'walk') return 'Only a part of the home folder was searched.';
  return [found, 'It could not look everywhere.'].filter(Boolean).join(' ');
}

export const nameOf = ({ name }: Pick<FoundFile, 'name'>) => revealHidden(name);

export const folderOf = ({ path, folder, isFolder }: FoundFile) => (isFolder ? path : folder);

export function factsOf({ folder, sizeBytes, changedAt }: FoundFile, now: number): string {
  const size = sizeBytes === undefined ? '' : formatBytes(sizeBytes);
  const changed = changedAt ? shortTime(changedAt, now) : '';
  const facts = [size, changed].filter(Boolean).join(' · ');
  return [facts, revealHidden(folder)].filter(Boolean).join('\n');
}

export function countOf({ items, complete, outdated }: Answer): string {
  if (outdated) return 'Not searched';
  if (items.length === 0) return 'Nothing found';
  return `${items.length}${complete ? '' : '+'} found`;
}
