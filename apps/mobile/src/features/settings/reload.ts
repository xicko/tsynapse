import { reloadAppAsync } from 'expo';
import { Platform } from 'react-native';

export function reload(): void {
  if (Platform.OS === 'web') window.location.reload();
  else void reloadAppAsync();
}
