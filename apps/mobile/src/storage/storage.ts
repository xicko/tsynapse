import { MMKV } from 'react-native-mmkv';

export const storage = new MMKV({ id: 'tsynapse' });

export const storageKeys = {
  hubUrl: 'hub-url',
  theme: 'theme',
  biometricLock: 'biometric-lock',
} as const;
