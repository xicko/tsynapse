import { socketUrl } from '@tsynapse/api';
import { useEffect, useEffectEvent, useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';

import type { OpenTerminal } from '../here/shells-here';
import { linkHere } from '../here/shell-link';

import { holdTerminal } from './held-terminals';
import { hubLink } from './hub-link';
import type { ConnectionState, TerminalConnection, TerminalLink } from './terminal-connection';
import { useLifecycle } from './use-lifecycle';
import { viewerName } from './viewer-name';

const outputWindow = 256 * 1024;

export function useTerminalLink({ id, here }: OpenTerminal): TerminalLink {
  const { route } = useHub();
  if (here) return linkHere(id);
  return hubLink(({ takeover }) => {
    const options = `window=${outputWindow}&viewer=${viewerName}&takeover=${takeover}`;
    return socketUrl(route.address(), `/terminals/${id}/stream?${options}`);
  });
}

export function useStream(
  { here }: OpenTerminal,
  connection: TerminalConnection,
  onEnd: () => void,
): ConnectionState {
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  const hasEnded = state.kind === 'gone' || state.kind === 'exited';
  const reportEnd = useEffectEvent(onEnd);
  useLifecycle(connection, { followsHub: !here });

  useEffect(() => holdTerminal(connection), [connection]);
  useEffect(() => connection.stop, [connection]);
  useEffect(() => {
    if (hasEnded) reportEnd();
  }, [hasEnded]);

  return state;
}
