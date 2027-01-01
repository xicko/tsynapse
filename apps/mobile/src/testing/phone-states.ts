import type {
  AppUpdateState,
  OwnerKeyState,
  RootState,
  ServiceState,
  WirelessAdbState,
} from 'tsynapse-native';

export const settled: ServiceState = {
  notificationsAllowed: true,
  approvalsPassDoNotDisturb: false,
  codesPassDoNotDisturb: false,
  showsAgentsAtWork: true,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  tailscaleInstalled: true,
  pushSetUp: true,
  lastMessageAt: null,
  connectionService: true,
  connectionNotices: true,
  largeFilesOverMobileData: false,
  takesAnswersFromElsewhere: false,
  savesIntoFolders: true,
  fetchesFiles: true,
  waitingNotifications: 0,
  waitingSince: null,
  leftOut: [],
  oneTimeCodesHidden: false,
  missesOneTimeCodes: false,
  packageName: 'com.example.tsynapse',
  root: null,
};

export const rooted: WirelessAdbState = {
  port: 5555,
  access: 'closed',
  afterRestart: 'unknown',
  otherModule: false,
  keptOpen: false,
};

export const rootIs = (use: RootState['use'], change: Partial<RootState> = {}): RootState => ({
  use,
  sendsCodes: true,
  leftAlone: [],
  failed: [],
  done: [],
  ...change,
});

export const setUpWithRoot: Partial<ServiceState> = {
  notificationsAllowed: true,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  oneTimeCodesHidden: false,
  missesOneTimeCodes: false,
};

export const upToDate: AppUpdateState = {
  step: 'current',
  release: '2026-12-22-0123456789ab',
  sizeBytes: 80_000_000,
  doneBytes: 0,
  detail: null,
  trial: null,
  versionName: '2026-12-22-0123456789ab',
  byItself: true,
  mayInstall: true,
  tookMillis: null,
  putOffAt: null,
  needsWifi: false,
};

export const noKey: OwnerKeyState = { state: 'missing', publicKey: null, code: null };

export const magiskAlone: Partial<WirelessAdbState> = { afterRestart: 'off' };
