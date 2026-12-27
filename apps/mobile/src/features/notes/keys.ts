export const noteKeys = {
  list: ['notes', 'list'],
  newest: ['notes', 'newest'],
  chats: ['notes', 'chats'],
  direct: ['notes', 'with'],
  with: (deviceId: string) => ['notes', 'with', deviceId],
  remove: ['notes', 'remove'],
} as const;
