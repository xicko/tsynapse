export const noteKeys = {
  list: ['notes', 'list'],
  remove: (noteId: string) => ['notes', 'remove', noteId],
} as const;
