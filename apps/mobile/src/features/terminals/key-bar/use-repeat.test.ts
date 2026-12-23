import { renderHook } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { useRepeat } from './use-repeat';

const onPress = jest.fn();

function hold(system: typeof Platform.OS) {
  jest.replaceProperty(Platform, 'OS', system);
  const { result, unmount } = renderHook(() => useRepeat(onPress));
  return { ...result.current, unmount };
}

beforeEach(() => {
  jest.useFakeTimers();
  onPress.mockReset();
});
afterEach(() => {
  jest.restoreAllMocks();
  jest.useRealTimers();
});

describe('in a browser', () => {
  test('a click is one key, however long nothing follows it', () => {
    const key = hold('web');
    key.onPointerDown?.();
    key.onPointerUp?.();
    key.onPress();
    jest.advanceTimersByTime(5_000);
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  test('a key repeats while it is held, and the click at the end adds none', () => {
    const key = hold('web');
    key.onPointerDown?.();
    jest.advanceTimersByTime(450 + 3 * 70);
    key.onPointerUp?.();
    key.onPress();
    jest.advanceTimersByTime(5_000);
    expect(onPress).toHaveBeenCalledTimes(4);
  });

  test('a click with the keyboard after that counts again', () => {
    const key = hold('web');
    key.onPointerDown?.();
    jest.advanceTimersByTime(450);
    key.onPointerUp?.();
    key.onPress();
    key.onPress();
    expect(onPress).toHaveBeenCalledTimes(2);
  });

  test.each(['onPointerCancel', 'onPointerLeave'] as const)('%s stops it', (leave) => {
    const key = hold('web');
    key.onPointerDown?.();
    jest.advanceTimersByTime(450);
    key[leave]?.();
    jest.advanceTimersByTime(5_000);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
});

test('on a phone a long press repeats until the finger is lifted', () => {
  const key = hold('ios');
  key.onLongPress?.();
  jest.advanceTimersByTime(2 * 70);
  key.onPressOut?.();
  jest.advanceTimersByTime(5_000);
  expect(onPress).toHaveBeenCalledTimes(3);
});

test('a key that goes away while it is held stops', () => {
  const key = hold('ios');
  key.onLongPress?.();
  key.unmount();
  jest.advanceTimersByTime(5_000);
  expect(onPress).toHaveBeenCalledTimes(1);
});
