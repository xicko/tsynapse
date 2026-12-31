export const mockLocationKeys = {
  list: ['mock-locations', 'list'],
  one: (deviceId: string) => ['mock-locations', 'one', deviceId],
} as const;
