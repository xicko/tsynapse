export const deviceKeys = {
  list: ['devices', 'list'],
  detail: (deviceId: string) => ['devices', 'detail', deviceId],
} as const;
