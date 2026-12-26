export type FileOrder = 'newest' | 'oldest' | 'size';

export const fileKeys = {
  lists: ['files', 'list'],
  list: (search: string, order: FileOrder = 'newest') => ['files', 'list', order, search],
  detail: (fileId: string) => ['files', 'detail', fileId],
  groups: ['files', 'group'],
  group: (groupId: string) => ['files', 'group', groupId],
  contents: ['files', 'contents'],
  contentsOf: (groupId: string) => ['files', 'contents', groupId],
  text: (fileId: string) => ['files', 'text', fileId],
  part: (fileId: string, begin: number, end: number) => ['files', 'part', fileId, begin, end],
  removal: ['files', 'removal'],
  space: ['files', 'space'],
  arrivals: ['files', 'arrivals'],
} as const;
