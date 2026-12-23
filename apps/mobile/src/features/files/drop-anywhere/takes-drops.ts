import { Platform } from 'react-native';

export const targetMark = 'data-send-to';

export function takesDropsFor(deviceId: string): object {
  return Platform.OS === 'web' ? { [targetMark]: deviceId } : {};
}
