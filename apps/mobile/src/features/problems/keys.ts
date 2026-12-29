export const problemKeys = {
  list: ['problems', 'list'],
  mute: ['problems', 'mute'],
  settle: (kind: string) => ['problems', 'settle', kind],
} as const;
