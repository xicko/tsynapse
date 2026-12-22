import { useEffect } from 'react';

import { useHub } from '@/hub/hub-session';

import type { DesktopShell } from './desktop-shell';
import { useDesktopStore } from './desktop-store';
import { createNewsReader } from './hub-news';
import { createNewsDesk } from './news-desk';
import { findShell } from './shell';

function HubNews({ shell }: { readonly shell: DesktopShell }) {
  const { api, listen } = useHub();

  useEffect(() => {
    const desk = createNewsDesk({
      read: createNewsReader(api),
      show: ({ title, body }) => void shell.notify(title, body).catch(() => undefined),
      isWatched: () => document.hasFocus(),
    });
    const stopListening = listen(desk.receive);
    return () => {
      stopListening();
      desk.close();
    };
  }, [api, listen, shell]);

  return null;
}

export function DesktopNotifications() {
  const wanted = useDesktopStore(({ state }) => state?.notifications ?? false);
  const shell = findShell();
  return shell && wanted ? <HubNews shell={shell} /> : null;
}
