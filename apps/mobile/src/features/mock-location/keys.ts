export const mockLocationKeys = {
  list: ['mock-locations', 'list'],
  one: (deviceId: string) => ['mock-locations', 'one', deviceId],
} as const;

export const mapKeys = {
  road: (by: string, points: readonly object[]) => ['map', 'road', by, points],
  places: (words: string) => ['map', 'places', words],
} as const;
