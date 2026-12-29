import { useEffect } from 'react';

import { useHub } from '@/hub/hub-session';

import { findShell } from '../shell';

import { needsPage } from './needs-page';
import { bringScrollPlacesBack, keepScrollPlaces } from './scroll-places';

export function RestWatch() {
  const { queryClient } = useHub();

  useEffect(() => (findShell() ? bringScrollPlacesBack() : undefined), []);

  useEffect(() => {
    if (!findShell()) return undefined;
    const allow = (event: Event) => {
      if (needsPage(queryClient)) return;
      keepScrollPlaces();
      event.preventDefault();
    };
    window.addEventListener('may-rest', allow);
    return () => window.removeEventListener('may-rest', allow);
  }, [queryClient]);

  return null;
}
