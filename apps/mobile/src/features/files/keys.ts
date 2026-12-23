export const fileKeys = {
  lists: ['files', 'list'],
  list: (search: string) => ['files', 'list', search],
  detail: (fileId: string) => ['files', 'detail', fileId],
  space: ['files', 'space'],
  arrivals: ['files', 'arrivals'],
} as const;
