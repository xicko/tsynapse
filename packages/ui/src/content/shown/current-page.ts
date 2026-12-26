import { Platform } from 'react-native';

export const isCurrentPage =
  Platform.OS === 'web' ? { 'aria-current': 'page' as const } : { 'aria-selected': true };
