export const terminalKeys = {
  list: ['terminals', 'list'],
  folders: (nodeId: string, prefix: string) => ['terminals', 'folders', nodeId, prefix],
  open: ['terminals', 'open'],
  close: ['terminals', 'close'],
} as const;
