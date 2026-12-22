import { MMKV } from 'react-native-mmkv';

export const storage = new MMKV({ id: 'tsynapse' });

export const storageKeys = {
  hubUrl: 'hub-url',
  theme: 'theme',
  biometricLock: 'biometric-lock',
  agentsSeen: 'agents-seen',
  agentsLastStart: 'agents-last-start',
} as const;
