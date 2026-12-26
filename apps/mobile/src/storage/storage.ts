import { MMKV } from 'react-native-mmkv';

export const storage = new MMKV({ id: 'tsynapse' });

export const storageKeys = {
  hubUrl: 'hub-url',
  hubHeard: 'hub-heard',
  hubRoute: 'hub-route',
  theme: 'theme',
  biometricLock: 'biometric-lock',
  lockAfter: 'lock-after',
  agentsSeen: 'agents-seen',
  agentsLastStart: 'agents-last-start',
  agentsAnswerer: 'agents-answerer',
  agentsWhen: 'agents-when',
  agentsLastLooks: 'agents-last-looks',
  terminalTextSize: 'terminal-text-size',
  terminalScreenReader: 'terminal-screen-reader',
  terminalFolders: 'terminal-folders',
  terminalOutlivesNode: 'terminal-outlives-node',
  lastTab: 'last-tab',
  tabOrder: 'tab-order',
  tabUse: 'tab-use',
  sidebarCollapsed: 'sidebar-collapsed',
  listWidth: 'list-width',
  panelWidth: 'panel-width',
  hiddenTroubles: 'hidden-troubles',
  phoneSetUp: 'phone-set-up',
  remoteMemory: 'remote-memory',
  recentEntries: 'recent-entries',
  lastFileTarget: 'last-file-target',
  seenArrivals: 'seen-arrivals',
  pinsExplained: 'pins-explained',
} as const;
