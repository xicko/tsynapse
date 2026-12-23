import { socketUrl } from '@tsynapse/api';
import { useEffect, useEffectEvent, useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';

import type { ConnectionState, TerminalConnection } from './terminal-connection';
import { useLifecycle } from './use-lifecycle';

const outputWindow = 256 * 1024;

export function useStreamUrl(terminalId: string): string {
  const { hubUrl } = useHub();
  return socketUrl(hubUrl, `/terminals/${terminalId}/stream?window=${outputWindow}`);
}

export function useStream(connection: TerminalConnection, onEnd: () => void): ConnectionState {
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  const hasEnded = state.kind === 'gone' || state.kind === 'exited';
  const reportEnd = useEffectEvent(onEnd);
  useLifecycle(connection);

  useEffect(() => connection.stop, [connection]);
  useEffect(() => {
    if (hasEnded) reportEnd();
  }, [hasEnded]);

  return state;
}
