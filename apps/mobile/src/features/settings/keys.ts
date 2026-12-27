export const settingsKeys = {
  current: ['settings', 'current'],
  change: ['settings', 'change'],
  lookout: ['settings', 'lookout'],
  changeLookout: ['settings', 'change-lookout'],
  timeZone: ['settings', 'time-zone'],
  backups: ['settings', 'backups'],
  thisDevice: ['settings', 'this-device'],
  licenses: (program: string) => ['settings', 'licenses', program],
} as const;
