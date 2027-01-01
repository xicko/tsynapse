import { socketUrl, type CameraView } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect, useState, useSyncExternalStore } from 'react';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import {
  createScreenConnection,
  LostScreen,
  type ScreenConnection,
} from '@/features/remote/screen/screen-connection';
import { encodeBase64 } from '@/features/terminals/connection/bytes';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { endsByItself } from '@/hub/let-pass';
import { unwrap } from '@/hub/unwrap';

import { cameraLadder, cameraQuality } from './camera-quality';
import { readPicture } from './picture';
import { randomId } from './random-id';
import type { PictureCommand } from './view/picture-types';

const openLimit = 45_000;
const hiddenLimit = 10_000;
const keptThere = 20_000;
const usedStep = 100_000;

const mayPass = (error: unknown, _wasLive: boolean, lostFor: number) =>
  error instanceof LostScreen && error.reason === undefined && lostFor < keptThere;

function useEndings(connection: ScreenConnection) {
  const { watchWay } = useHub();
  const isFocused = useIsFocused();
  useEffect(() => {
    if (!isFocused) return undefined;
    let leaving: ReturnType<typeof setTimeout> | undefined;
    const onAppState = (state: AppStateStatus) => {
      clearTimeout(leaving);
      if (state === 'active') return;
      if (Platform.OS === 'web') leaving = setTimeout(connection.stop, hiddenLimit);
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
      connection.stop();
    };
  }, [connection, isFocused, watchWay]);
}

type Listeners = {
  readonly run: (command: PictureCommand) => void;
  readonly onView: (view: CameraView) => void;
  readonly onUsed: (bytes: number) => void;
};

type Hub = Pick<ReturnType<typeof useHub>, 'api' | 'route'>;

function createLook({ api, route }: Hub, deviceId: string, { run, onView, onUsed }: Listeners) {
  let cameraId = '';
  let received = 0;
  const connection = createScreenConnection({
    ladder: cameraLadder,
    keepsScreen: true,
    read: readPicture,
    say: cameraQuality,
    mayPass,
    open: async (quality) => {
      const body = {
        attemptId: randomId(),
        deviceId,
        cameraId,
        quality: cameraQuality(quality),
      };
      const opened = await unwrap(
        api.POST('/camera-views', { body, fetch: hubFetchWithin(openLimit) }),
      );
      onView(opened);
      const { id } = opened;
      return { id, addressOf: () => socketUrl(route.address(), `/camera-views/${id}/stream`) };
    },
    close: (viewId) => {
      const params = { path: { viewId } };
      void ignoreMissing(api.DELETE('/camera-views/{viewId}', { params })).catch(endsByItself);
    },
    onPacket: (bytes) => {
      received += bytes.length;
      onUsed(Math.floor(received / usedStep) * usedStep);
      const { data } = readPicture(bytes) ?? {};
      if (!data) return;
      if (Platform.OS === 'web') run({ do: 'show', bytes: data });
      else run({ do: 'read', base64: encodeBase64(data) });
    },
  });
  return {
    connection,
    look: (wanted: string) => {
      connection.stop();
      cameraId = wanted;
      received = 0;
      onUsed(0);
      connection.start();
    },
  };
}

export function useCamera(deviceId: string, run: Listeners['run']) {
  const hub = useHub();
  const [used, setUsed] = useState(0);
  const [view, setView] = useState<CameraView>();
  const [{ connection, look }] = useState(() =>
    createLook(hub, deviceId, { run, onView: setView, onUsed: setUsed }),
  );
  const state = useSyncExternalStore(connection.subscribe, connection.getState);
  const { kind } = state;
  useEndings(connection);
  useEffect(() => {
    if (kind !== 'live' && kind !== 'waiting') run({ do: 'clear' });
  }, [kind, run]);

  return { state, used, endsAt: view?.endsAt, fit: connection.fit, look, stop: connection.stop };
}

export type CameraLook = ReturnType<typeof useCamera>;
