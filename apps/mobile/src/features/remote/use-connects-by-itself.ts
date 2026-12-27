import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { remoteKeys } from './keys';

const nodeKeepsIdleFor = 10 * 60_000;

type Situation = {
  readonly deviceId: string;
  readonly focused: boolean;
  readonly online: boolean;
  readonly isReady: boolean;
  readonly isMissing: boolean;
  readonly mayConnect: boolean;
  readonly connect: () => void;
  readonly forgetAttempt: () => void;
};

export function useConnectsByItself(situation: Situation): void {
  useOneAttempt(situation);
  useForgottenAttempt(situation);
  useFreshAnswers(situation);
}

function useOneAttempt({
  focused,
  online,
  isReady,
  isMissing,
  mayConnect,
  connect,
}: Situation): void {
  const tried = useRef(false);
  const readyAt = useRef(0);
  const connectsNow = focused && online && !isMissing && !isReady && mayConnect;

  useEffect(() => {
    if (!isReady) return undefined;
    readyAt.current = Date.now();
    return () => {
      if (Date.now() - readyAt.current < nodeKeepsIdleFor) tried.current = false;
    };
  }, [isReady]);

  useEffect(() => {
    if (!focused || !online || isMissing) tried.current = false;
  }, [focused, online, isMissing]);

  useEffect(() => {
    if (!connectsNow || tried.current) return;
    tried.current = true;
    connect();
  }, [connectsNow, connect]);
}

function useForgottenAttempt({ online, isReady, isMissing, forgetAttempt }: Situation): void {
  useEffect(() => {
    if ((isReady && online) || isMissing) forgetAttempt();
  }, [isReady, online, isMissing, forgetAttempt]);
}

function useFreshAnswers({ deviceId, focused, online, isReady, forgetAttempt }: Situation): void {
  const queryClient = useQueryClient();
  const before = useRef({ focused, online });

  useEffect(() => {
    const last = before.current;
    before.current = { focused, online };
    if (last.online && !online) forgetAttempt();
    if (last.online !== online || (focused && !last.focused)) {
      void queryClient.invalidateQueries({ queryKey: remoteKeys.connections });
    }
  }, [focused, online, forgetAttempt, queryClient]);

  useEffect(() => {
    if (!isReady) return;
    void queryClient.refetchQueries({
      queryKey: remoteKeys.apps(deviceId),
      type: 'active',
      predicate: ({ state }) => state.status === 'error',
    });
  }, [isReady, deviceId, queryClient]);
}
