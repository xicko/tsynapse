import { router, usePathname } from 'expo-router';
import { useEffect } from 'react';
import { tsynapseNative, type PushMessages } from 'tsynapse-native';

import { screenFor } from './opened-message';

function showOpenedMessage(push: PushMessages) {
  const message = push.takeOpened();
  const screen = message ? screenFor(message) : undefined;
  if (screen) router.navigate(screen);
}

export function PhoneServices() {
  const firstScreenIsOpen = usePathname() !== '/';

  useEffect(() => {
    tsynapseNative.services?.start();
  }, []);

  useEffect(() => {
    const { push } = tsynapseNative;
    if (!push || !firstScreenIsOpen) return;
    showOpenedMessage(push);
    return push.onOpened(() => showOpenedMessage(push));
  }, [firstScreenIsOpen]);

  return null;
}
