import { storage, storageKeys } from '@/storage/storage';

export type Tabs = readonly string[];

const isId = (value: unknown) => typeof value === 'string';

export function savedTabs(): Tabs {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.terminalTabs) ?? '[]');
    return Array.isArray(saved) ? saved.filter(isId) : [];
  } catch {
    return [];
  }
}

export const saveTabs = (tabs: Tabs) => storage.set(storageKeys.terminalTabs, JSON.stringify(tabs));

export function tabsWith(tabs: Tabs, shown: Tabs, isThere: (id: string) => boolean): Tabs {
  const added = shown.filter((id) => !tabs.includes(id));
  const kept = tabs.filter(isThere);
  return added.length === 0 && kept.length === tabs.length ? tabs : [...kept, ...added];
}

export function tabBeside(tabs: Tabs, id: string): string | undefined {
  const place = tabs.indexOf(id);
  return place < 0 ? tabs.at(-1) : (tabs[place + 1] ?? tabs[place - 1]);
}

export function tabAfter(tabs: Tabs, id: string | undefined, step: 1 | -1): string | undefined {
  const place = id === undefined ? -1 : tabs.indexOf(id);
  if (place < 0) return step > 0 ? tabs[0] : tabs.at(-1);
  return tabs[(place + step + tabs.length) % tabs.length];
}
