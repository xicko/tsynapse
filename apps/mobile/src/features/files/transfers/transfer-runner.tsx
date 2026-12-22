import { onlineManager } from '@tanstack/react-query';
import { useEffect } from 'react';
import { AppState } from 'react-native';

import { useHub } from '@/hub/hub-session';

import { isRunning } from './transfer';
import { useLeaveWarning } from './use-leave-warning';
import { useTransferEngine, useTransfers } from './use-transfers';

export function TransferRunner() {
  const { events } = useHub();
  const engine = useTransferEngine();
  const uploading = useTransfers().some(
    (transfer) => transfer.record.kind === 'upload' && isRunning(transfer),
  );
  useLeaveWarning(uploading);

  useEffect(() => {
    engine.start();
    const unsubscribe = [
      events.subscribe(() => {
        if (events.getStatus() === 'open') engine.wake();
      }),
      onlineManager.subscribe((online) => {
        if (online) engine.wake();
      }),
    ];
    const appState = AppState.addEventListener('change', (state) => {
      if (state === 'active') engine.wake();
    });
    return () => {
      appState.remove();
      for (const end of unsubscribe) end();
      engine.stop();
    };
  }, [engine, events]);

  return null;
}
