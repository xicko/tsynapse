import { usePathname } from 'expo-router';
import { useEffect } from 'react';
import { AppState } from 'react-native';
import { tsynapseNative, type PushMessages } from 'tsynapse-native';

import { isLocked, useLockStore } from '@/lock/lock-store';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

import { screenFor } from './opened-message';

async function showOpenedMessage(push: PushMessages) {
  const message = push.takeOpened();
  const screen = message ? screenFor(message) : undefined;
  if (!screen) return;
  await closeSheets();
  openPage(screen);
}

function useTellPage(pathname: string, hidden: boolean) {
  useEffect(() => {
    const { push } = tsynapseNative;
    if (!push) return;
    const tell = (state: string | null | undefined) => {
      const isAway = state === 'background' || state === 'inactive';
      push.setPageOnScreen(hidden || isAway ? null : pathname);
    };
    tell(AppState.currentState);
    const subscription = AppState.addEventListener('change', tell);
    return () => subscription.remove();
  }, [pathname, hidden]);
}

export function PhoneServices() {
  const pathname = usePathname();
  const firstScreenIsOpen = pathname !== '/';
  const locked = useLockStore(isLocked);

  useTellPage(pathname, locked);

  useEffect(() => {
    tsynapseNative.services?.start();
  }, []);

  useEffect(() => {
    const { push } = tsynapseNative;
    if (!push || !firstScreenIsOpen || locked) return;
    const show = () => void showOpenedMessage(push);
    show();
    return push.onOpened(show);
  }, [firstScreenIsOpen, locked]);

  return null;
}
