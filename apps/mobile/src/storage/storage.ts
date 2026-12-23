import { MMKV } from 'react-native-mmkv';

export const storage = new MMKV({ id: 'tsynapse' });

export const storageKeys = {
  hubUrl: 'hub-url',
  hubHeard: 'hub-heard',
  theme: 'theme',
  biometricLock: 'biometric-lock',
  lockAfter: 'lock-after',
  agentsSeen: 'agents-seen',
  agentsLastStart: 'agents-last-start',
  terminalTextSize: 'terminal-text-size',
  terminalScreenReader: 'terminal-screen-reader',
  lastTab: 'last-tab',
  sidebarCollapsed: 'sidebar-collapsed',
  listWidth: 'list-width',
  hiddenTroubles: 'hidden-troubles',
  phoneSetUp: 'phone-set-up',
  remoteDevice: 'remote-device',
  recentEntries: 'recent-entries',
  lastFileTarget: 'last-file-target',
} as const;
