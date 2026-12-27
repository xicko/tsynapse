import { t } from '@lingui/core/macro';
import { useSettled } from '@/components/use-settled';
import { shortestSearch } from '@/features/files/search/search-queries';
import { useHub } from '@/hub/hub-session';

import { useComputerEntries, useDeviceEntries } from './device-entries';
import type { Entry } from './entry';
import { findEntries } from './find-entries';
import { askEntry, searchEntry, useActionEntries, usePageEntries } from './page-entries';
import { usePaletteStore } from './palette-store';
import {
  useFileEntries,
  useJobEntries,
  useProjectEntries,
  useSessionEntries,
  useTerminalEntries,
} from './work-entries';

type EntryGroup = { readonly title?: string; readonly entries: readonly Entry[] };

export function useEntryGroups(typed: string) {
  const wanted = typed.trim();
  const { hubUrl } = useHub();
  const recent = usePaletteStore((state) => state.recent);
  const pages = usePageEntries();
  const actions = useActionEntries();
  const ask = askEntry(wanted, hubUrl);
  const everywhere = searchEntry(wanted);
  const parts = [
    useDeviceEntries(),
    useProjectEntries(),
    useSessionEntries(),
    useTerminalEntries(),
    useJobEntries(),
    useComputerEntries(),
    useFileEntries(useSettled(wanted)),
  ];
  const entries = [...pages, ...actions, ...parts.flatMap((part) => part.entries)];
  const used = recent.flatMap(
    (id) => [...entries, ask, everywhere].find((entry) => entry.id === id) ?? [],
  );
  const unused = (some: readonly Entry[]) => some.filter((entry) => !used.includes(entry));
  const start: readonly EntryGroup[] = [
    { title: t`Used last`, entries: used },
    { title: t`Actions`, entries: unused([ask, ...actions, everywhere]) },
    { title: t`Pages`, entries: unused(pages) },
  ];
  const below = wanted.length >= shortestSearch ? [ask, everywhere] : [];
  const groups = wanted ? [{ entries: [...findEntries(entries, wanted), ...below] }] : start;
  return {
    groups: groups.filter((group) => group.entries.length > 0),
    isPending: parts.some((part) => part.isPending),
    isMissing: parts.some((part) => part.isError),
  };
}
