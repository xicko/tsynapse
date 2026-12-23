import { findShell } from '@/desktop/shell';
import type { PlaceName } from '@/navigation/places';
import { tabs } from '@/navigation/tabs';

import { shortcutLabel } from './use-shortcut';

export type PageKey = { readonly name: PlaceName; readonly letter: string };

export const pageKeys: readonly PageKey[] = [
  ...tabs.map(({ name }, index) => ({ name, letter: String(index + 1) })),
  { name: 'settings', letter: ',' },
];

export const hasPageKeys = () => findShell() !== undefined;

export function pageKeyLabel(name: PlaceName): string | undefined {
  const key = pageKeys.find((page) => page.name === name);
  return key && hasPageKeys() ? shortcutLabel(key.letter) : undefined;
}
