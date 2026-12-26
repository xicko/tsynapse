export const deviceKeys = {
  list: ['devices', 'list'],
  details: ['devices', 'detail'],
  detail: (deviceId: string) => ['devices', 'detail', deviceId],
  programs: (deviceId: string) => ['devices', 'programs', deviceId],
  presence: ['devices', 'presence'],
  configChange: ['devices', 'config-change'],
  wake: (deviceId: string) => ['devices', 'wake', deviceId],
  power: (deviceId: string) => ['devices', 'power', deviceId],
} as const;
