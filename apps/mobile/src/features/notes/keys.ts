export const noteKeys = {
  list: ['notes', 'list'],
  send: ['notes', 'send'],
  remove: (noteId: string) => ['notes', 'remove', noteId],
} as const;
