export const terminalKeys = {
  list: ['terminals', 'list'],
  folders: (nodeId: string, prefix: string) => ['terminals', 'folders', nodeId, prefix],
  open: ['terminals', 'open'],
  close: ['terminals', 'close'],
  join: ['terminals', 'join'],
  change: ['terminals', 'change'],
  tmux: ['terminals', 'tmux'],
  endTmux: ['terminals', 'end-tmux'],
  watch: (nodeId: string) => ['terminals', 'watch', nodeId],
} as const;
