import { router, usePathname } from 'expo-router';
import { useEffect } from 'react';
import { tsynapseNative, type PushMessages } from 'tsynapse-native';

import { closeSheets } from '@/navigation/close-sheets';

import { screenFor } from './opened-message';

async function showOpenedMessage(push: PushMessages) {
  const message = push.takeOpened();
  const screen = message ? screenFor(message) : undefined;
  if (!screen) return;
  await closeSheets();
  router.navigate(screen);
}

export function PhoneServices() {
  const firstScreenIsOpen = usePathname() !== '/';

  useEffect(() => {
    tsynapseNative.services?.start();
  }, []);

  useEffect(() => {
    const { push } = tsynapseNative;
    if (!push || !firstScreenIsOpen) return;
    const show = () => void showOpenedMessage(push);
    show();
    return push.onOpened(show);
  }, [firstScreenIsOpen]);

  return null;
}
