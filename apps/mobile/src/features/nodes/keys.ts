export const nodeKeys = {
  list: ['nodes', 'list'],
  install: ['nodes', 'install-commands'],
  remove: (nodeId: string) => ['nodes', 'remove', nodeId],
  updates: (nodeId: string) => ['nodes', 'updates', nodeId],
  trust: (nodeId: string, capability: string) => ['nodes', 'trust', nodeId, capability],
} as const;
