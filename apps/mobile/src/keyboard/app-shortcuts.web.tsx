import { usePathname } from 'expo-router';

import { changeSize } from '@/desktop/size';
import { useKeepsFullScreen } from '@/desktop/use-keeps-full-screen';
import { useNextTerminal } from '@/features/terminals/use-next-terminal';
import { goTo } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { useOneKeyStore } from './one-key-store';
import { hasPageKeys, pageKeys, pageLetters, type PageKey } from './page-keys';
import { useHistoryKeys, useKeyAfter, usePlainKey, useShortcut, useSizeKeys } from './use-shortcut';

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

function PageLetters({ enabled }: { readonly enabled: boolean }) {
  const pathname = usePathname();
  const runs = pageLetters().map(
    ({ name, letter }) => [letter, () => goTo(name, pathname)] as const,
  );
  useKeyAfter('g', Object.fromEntries(runs), enabled);
  return null;
}

export function AppShortcuts() {
  const inApp = hasPageKeys();
  const openTerminal = useNextTerminal();
  const withOneKey = useOneKeyStore((state) => state.isOn);
  usePlainKey('/', search, withOneKey);
  usePlainKey('?', showShortcuts, withOneKey);
  useShortcut('/', showShortcuts, { whileTyping: false });
  useShortcut('f', search, { enabled: inApp });
  useShortcut('t', () => void openTerminal(), { enabled: inApp, inTerminal: 't' });
  useSizeKeys(changeSize, inApp);
  useHistoryKeys(inApp);
  useKeepsFullScreen(inApp);
  if (!inApp) return <PageLetters enabled={withOneKey} />;
  return pageKeys.map((page) => <PageShortcut key={page.name} {...page} />);
}
