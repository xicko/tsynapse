import { act } from '@testing-library/react-native';
import { Dimensions } from 'react-native';

const original = { window: Dimensions.get('window'), screen: Dimensions.get('screen') };

export function resizeWindow(width: number, fontScale = 1): void {
  const size = { width, height: 800, scale: 2, fontScale };
  act(() => Dimensions.set({ window: size, screen: size }));
}

export function restoreWindow(): void {
  act(() => Dimensions.set(original));
}
