import { findShell } from '@/desktop/shell';
import { ownPages, type PlaceName } from '@/navigation/places';
import { tabs } from '@/navigation/tabs';

import { shortcutLabel } from './use-shortcut';

const digits = 9;

export type PageKey = { readonly name: PlaceName; readonly letter: string };

export const pageKeys: readonly PageKey[] = [
  ...tabs.slice(0, digits).map(({ name }, index) => ({ name, letter: String(index + 1) })),
  { name: 'settings', letter: ',' },
];

const letters: Readonly<Record<PlaceName, string>> = {
  devices: 'd',
  notifications: 'n',
  agents: 'a',
  message: 'c',
  storage: 'f',
  terminal: 't',
  crons: 's',
  copied: 'v',
  settings: ',',
};

export const pageLetters = () =>
  [...tabs, ...ownPages].map(({ name, title }) => ({ name, title, letter: letters[name] }));

export const hasPageKeys = () => findShell() !== undefined;

export function pageKeyLabel(name: PlaceName): string | undefined {
  const key = pageKeys.find((page) => page.name === name);
  return key && hasPageKeys() ? shortcutLabel(key.letter) : undefined;
}
