import { useSettled } from '@/components/use-settled';
import { shortestSearch } from '@/features/files/search/search-queries';

import { useComputerEntries, useDeviceEntries } from './device-entries';
import type { Entry } from './entry';
import { findEntries } from './find-entries';
import { searchEntry, useActionEntries, usePageEntries } from './page-entries';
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
  const recent = usePaletteStore((state) => state.recent);
  const pages = usePageEntries();
  const actions = useActionEntries();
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
    (id) => [...entries, everywhere].find((entry) => entry.id === id) ?? [],
  );
  const unused = (some: readonly Entry[]) => some.filter((entry) => !used.includes(entry));
  const start: readonly EntryGroup[] = [
    { title: 'Used last', entries: used },
    { title: 'Actions', entries: unused([...actions, everywhere]) },
    { title: 'Pages', entries: unused(pages) },
  ];
  const onComputers = wanted.length >= shortestSearch ? [everywhere] : [];
  const groups = wanted ? [{ entries: [...findEntries(entries, wanted), ...onComputers] }] : start;
  return {
    groups: groups.filter((group) => group.entries.length > 0),
    isPending: parts.some((part) => part.isPending),
    isMissing: parts.some((part) => part.isError),
  };
}
