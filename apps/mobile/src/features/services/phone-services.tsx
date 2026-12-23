import { usePathname } from 'expo-router';
import { useEffect } from 'react';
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

export function PhoneServices() {
  const firstScreenIsOpen = usePathname() !== '/';
  const locked = useLockStore(isLocked);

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
