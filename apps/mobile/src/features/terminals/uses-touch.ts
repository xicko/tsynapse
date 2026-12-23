import { Platform } from 'react-native';

export function usesTouch(): boolean {
  return Platform.OS !== 'web' || window.matchMedia('(pointer: coarse)').matches;
}
