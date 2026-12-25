import { socketUrl } from '@tsynapse/api';
import { useEffect, useEffectEvent, useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';

import { holdTerminal } from './held-terminals';
import type { ConnectionState, StreamAddress, TerminalConnection } from './terminal-connection';
import { useLifecycle } from './use-lifecycle';
import { viewerName } from './viewer-name';

const outputWindow = 256 * 1024;

export function useStreamAddress(terminalId: string): StreamAddress {
  const { route } = useHub();
  return ({ takeover }) => {
    const options = `window=${outputWindow}&viewer=${viewerName}&takeover=${takeover}`;
    return socketUrl(route.address(), `/terminals/${terminalId}/stream?${options}`);
  };
}

export function useStream(connection: TerminalConnection, onEnd: () => void): ConnectionState {
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  const hasEnded = state.kind === 'gone' || state.kind === 'exited';
  const reportEnd = useEffectEvent(onEnd);
  useLifecycle(connection);

  useEffect(() => holdTerminal(connection), [connection]);
  useEffect(() => connection.stop, [connection]);
  useEffect(() => {
    if (hasEnded) reportEnd();
  }, [hasEnded]);

  return state;
}
