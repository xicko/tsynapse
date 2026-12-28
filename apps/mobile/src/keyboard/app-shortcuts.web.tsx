import { usePathname } from 'expo-router';

import { changeSize } from '@/desktop/size';
import { useNextTerminal } from '@/features/terminals/use-next-terminal';
import { goTo } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { useOneKeyStore } from './one-key-store';
import { hasPageKeys, pageKeys, type PageKey } from './page-keys';
import { usePlainKey, useShortcut, useSizeKeys } from './use-shortcut';

const isDrawn = (field: HTMLElement) => field.getClientRects().length > 0;

function search() {
  const fields = document.querySelectorAll<HTMLInputElement>('input[role=searchbox]');
  const field = Array.from(fields).find(isDrawn);
  field?.focus();
  field?.select();
}

const showShortcuts = () => void openSheet('shortcuts-sheet');

function PageShortcut({ name, letter }: PageKey) {
  const pathname = usePathname();
  useShortcut(letter, () => goTo(name, pathname));
  return null;
}

export function AppShortcuts() {
  const inApp = hasPageKeys();
  const openTerminal = useNextTerminal();
  const withOneKey = useOneKeyStore((state) => state.isOn);
  usePlainKey('/', search, withOneKey);
  usePlainKey('?', showShortcuts, withOneKey);
  useShortcut('f', search, { enabled: inApp });
  useShortcut('t', () => void openTerminal(), { enabled: inApp, inTerminal: 't' });
  useSizeKeys(changeSize, inApp);
  return inApp ? pageKeys.map((page) => <PageShortcut key={page.name} {...page} />) : null;
}
