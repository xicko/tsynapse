import { act } from '@testing-library/react-native';
import { useSyncExternalStore } from 'react';

export enum BatteryState {
  UNKNOWN = 0,
  UNPLUGGED = 1,
  CHARGING = 2,
  FULL = 3,
  NOT_CHARGING = 4,
}

type Listener = () => void;

const unknown = { batteryLevel: -1, batteryState: BatteryState.UNKNOWN, lowPowerMode: false };
const listeners = new Set<Listener>();
let current = unknown;

function follow(listener: Listener) {
  listeners.add(listener);
  return { remove: () => listeners.delete(listener) };
}

export const addBatteryLevelListener = follow;
export const addBatteryStateListener = follow;

export function getPowerStateAsync(): Promise<typeof unknown> {
  return Promise.resolve(current);
}

export function changeBattery(batteryLevel: number, batteryState: BatteryState) {
  current = { ...current, batteryLevel, batteryState };
  act(() => listeners.forEach((listener) => listener()));
}

export function saveBattery(lowPowerMode: boolean) {
  current = { ...current, lowPowerMode };
  act(() => listeners.forEach((listener) => listener()));
}

const listenTo = (listener: Listener) => follow(listener).remove;

export const useLowPowerMode = () => useSyncExternalStore(listenTo, () => current.lowPowerMode);

export function resetBattery() {
  current = unknown;
  listeners.clear();
}
