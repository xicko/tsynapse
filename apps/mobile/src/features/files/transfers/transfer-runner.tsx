import { useEffect } from 'react';

import { onHubBack } from '@/events/on-hub-back';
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
    const unfollow = onHubBack(events, engine.wake);
    return () => {
      unfollow();
      engine.stop();
    };
  }, [engine, events]);

  return null;
}
