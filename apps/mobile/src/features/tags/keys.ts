export const tagKeys = {
  list: ['tags', 'list'],
  nfc: ['tags', 'nfc'],
  remove: (tagId: string) => ['tags', 'remove', tagId],
} as const;
