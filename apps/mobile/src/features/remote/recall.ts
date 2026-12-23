import { useRef } from 'react';
import { Platform } from 'react-native';

import { commandsOn } from './recent-commands';
import { useRemoteStore } from './remote-store';

type KeyEvent = {
  readonly nativeEvent: { readonly key: string };
  readonly preventDefault: () => void;
};

type Place = { readonly position: number; readonly typed: string };

const steps: Readonly<Record<string, number>> = { ArrowUp: 1, ArrowDown: -1 };
const atTheField: Place = { position: -1, typed: '' };

export function useRecall(deviceId: string, draft: string, show: (text: string) => void) {
  const place = useRef(atTheField);

  const recall = (event: KeyEvent) => {
    const step = steps[event.nativeEvent.key];
    if (Platform.OS !== 'web' || step === undefined) return;
    event.preventDefault();
    const commands = commandsOn(useRemoteStore.getState().commands, deviceId);
    const { position, typed } = place.current;
    const next = position + step;
    if (next < -1 || next >= commands.length) return;
    const kept = position === -1 ? draft : typed;
    place.current = { position: next, typed: kept };
    show(commands[next]?.text ?? kept);
  };

  const forgetPlace = () => {
    place.current = atTheField;
  };

  return { recall, forgetPlace };
}
