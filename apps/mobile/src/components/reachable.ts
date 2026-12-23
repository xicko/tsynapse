import { Platform } from 'react-native';

export const reachable = Platform.OS === 'web' ? {} : { accessible: true };
