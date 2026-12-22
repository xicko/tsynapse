import { showToast } from '@tsynapse/ui';
import { useEffect, useRef } from 'react';

import { useEventsStatus } from './use-events-status';

export function ConnectionToasts() {
  const status = useEventsStatus();
  const announced = useRef<'connected' | 'disconnected' | undefined>(undefined);

  useEffect(() => {
    if (status === 'open' && announced.current !== 'connected') {
      announced.current = 'connected';
      showToast({ title: 'Connected to the hub' });
    }
    if (status === 'waiting' && announced.current === 'connected') {
      announced.current = 'disconnected';
      showToast({ title: 'Disconnected from the hub', tone: 'error' });
    }
  }, [status]);

  return null;
}
