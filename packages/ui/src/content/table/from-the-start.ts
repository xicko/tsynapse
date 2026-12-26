import { Platform } from 'react-native';

export const fromTheStart = Platform.OS === 'web' ? { style: { textAlign: 'start' } as const } : {};
