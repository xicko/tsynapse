import { useEffect, useRef } from 'react';
import { Platform } from 'react-native';

const repeatAfter = 450;
const repeatEvery = 70;

export function useRepeat(onPress: () => void) {
  const waiting = useRef<ReturnType<typeof setTimeout>>(undefined);
  const repeating = useRef<ReturnType<typeof setInterval>>(undefined);
  const hasRepeated = useRef(false);

  const stop = () => {
    clearTimeout(waiting.current);
    clearInterval(repeating.current);
  };
  const repeat = () => {
    stop();
    hasRepeated.current = true;
    onPress();
    repeating.current = setInterval(onPress, repeatEvery);
  };

  useEffect(
    () => () => {
      clearTimeout(waiting.current);
      clearInterval(repeating.current);
    },
    [],
  );

  if (Platform.OS !== 'web') return { onPress, onLongPress: repeat, onPressOut: stop };
  return {
    onPress: () => {
      if (!hasRepeated.current) onPress();
      hasRepeated.current = false;
    },
    onPointerDown: () => {
      stop();
      hasRepeated.current = false;
      waiting.current = setTimeout(repeat, repeatAfter);
    },
    onPointerUp: stop,
    onPointerCancel: stop,
    onPointerLeave: stop,
    onContextMenu: (event: { preventDefault: () => void }) => event.preventDefault(),
  };
}
