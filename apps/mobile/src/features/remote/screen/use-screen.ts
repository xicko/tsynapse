import { socketUrl, type Device } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import { decodeBase64, encodeBase64, type Bytes } from '@/features/terminals/connection/bytes';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { endsByItself } from '@/hub/let-pass';
import { unwrap } from '@/hub/unwrap';

import { useRemoteStore } from '../remote-store';

import { mayPass } from './may-pass';
import type { PlayerCommand, PlayerHandle } from './player/player-types';
import { createScreenConnection, type ScreenConnection } from './screen-connection';

const openLimit = 45_000;
const hiddenLimit = 30_000;

function useStream(connection: ScreenConnection) {
  const { watchWay } = useHub();
  const isFocused = useIsFocused();

  useEffect(() => {
    if (!isFocused) return undefined;
    connection.start();
    return connection.stop;
  }, [connection, isFocused]);

  useEffect(() => {
    if (!isFocused) return undefined;
    let leaving: ReturnType<typeof setTimeout> | undefined;
    const onAppState = (state: AppStateStatus) => {
      clearTimeout(leaving);
      if (state === 'active') connection.resume();
      else if (Platform.OS === 'web') leaving = setTimeout(connection.stop, hiddenLimit);
      else if (state === 'background') connection.stop();
    };
    const appState = AppState.addEventListener('change', onAppState);
    const stopWatching = watchWay({
      onLost: connection.interrupt,
      onChanged: connection.interrupt,
    });
    return () => {
      clearTimeout(leaving);
      appState.remove();
      stopWatching();
    };
  }, [connection, isFocused, watchWay]);
}

export function useScreen(device: Device) {
  const { api, route } = useHub();
  const { id: deviceId } = device;
  const quality = useRemoteStore((state) => state.quality);
  const player = useRef<PlayerHandle>(null);

  const [run] = useState(
    () => (command: PlayerCommand) =>
      player.current?.run(command as unknown as Parameters<PlayerHandle['run']>[0]),
  );
  const [connection] = useState(() =>
    createScreenConnection({
      open: async (wanted, dark) => {
        const { id } = await unwrap(
          api.POST('/screens', {
            body: { deviceId, quality: wanted, dark },
            fetch: hubFetchWithin(openLimit),
          }),
        );
        return { id, addressOf: () => socketUrl(route.address(), `/screens/${id}/stream`) };
      },
      close: (screenId) => {
        const path = { screenId };
        void ignoreMissing(api.DELETE('/screens/{screenId}', { params: { path } })).catch(
          endsByItself,
        );
      },
      onPacket: (bytes) =>
        run(
          Platform.OS === 'web'
            ? { do: 'show', bytes }
            : { do: 'read', base64: encodeBase64(bytes) },
        ),
      mayPass,
    }),
  );
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  useEffect(() => connection.choose(quality), [connection, quality]);
  useStream(connection);

  return {
    player,
    connection,
    state,
    run,
    send: (messages: readonly Bytes[]) => messages.forEach(connection.send),
    forward: (base64: string) => connection.send(decodeBase64(base64)),
  };
}
