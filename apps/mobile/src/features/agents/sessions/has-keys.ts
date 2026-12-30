import { Platform } from 'react-native';

import { useHasSidebar } from '@/navigation/layout-store';

export function useHasKeys(): boolean {
  return useHasSidebar() && Platform.OS === 'web';
}
