import type { Battery } from '@tsynapse/api';
import {
  addBatteryLevelListener,
  addBatteryStateListener,
  BatteryState,
  getPowerStateAsync,
} from 'expo-battery';
import { useEffect } from 'react';
import { AppState, Platform } from 'react-native';

import { useHub } from '@/hub/hub-session';
import { triedAgainLater } from '@/hub/let-pass';
import { unwrap } from '@/hub/unwrap';

const onPower = new Set([BatteryState.CHARGING, BatteryState.FULL]);

async function measure(): Promise<Battery | undefined> {
  const { batteryLevel, batteryState } = await getPowerStateAsync();
  if (batteryLevel < 0) return undefined;
  return {
    level: Math.round(batteryLevel * 100),
    charging: onPower.has(batteryState),
    measuredAt: new Date().toISOString(),
  };
}

export function OwnBattery() {
  const { api } = useHub();

  useEffect(() => {
    if (Platform.OS !== 'ios') return;
    let ownId: string | undefined;

    const report = async () => {
      const body = await measure();
      if (!body) return;
      ownId ??= (await unwrap(api.GET('/me'))).deviceId;
      await api.PUT('/devices/{deviceId}/battery', { params: { path: { deviceId: ownId } }, body });
    };
    const send = () => void report().catch(triedAgainLater);

    send();
    const changes = [
      addBatteryLevelListener(send),
      addBatteryStateListener(send),
      AppState.addEventListener('change', (state) => {
        if (state === 'active') send();
      }),
    ];
    return () => changes.forEach((change) => change.remove());
  }, [api]);

  return null;
}
