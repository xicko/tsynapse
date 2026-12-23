import { findShell } from '@/desktop/shell';
import type { PlaceName } from '@/navigation/places';
import { tabs } from '@/navigation/tabs';

import { shortcutLabel } from './use-shortcut';

const numbered: readonly PlaceName[] = [...tabs.map(({ name }) => name), 'nodes'];

export type PageKey = { readonly name: PlaceName; readonly letter: string };

export const pageKeys: readonly PageKey[] = [
  ...numbered.map((name, index) => ({ name, letter: String(index + 1) })),
  { name: 'settings', letter: ',' },
];

export const hasPageKeys = () => findShell() !== undefined;

export function pageKeyLabel(name: PlaceName): string | undefined {
  const key = pageKeys.find((page) => page.name === name);
  return key && hasPageKeys() ? shortcutLabel(key.letter) : undefined;
}
