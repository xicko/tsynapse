export const nodeKeys = {
  list: ['nodes', 'list'],
  remove: (nodeId: string) => ['nodes', 'remove', nodeId],
  trust: (nodeId: string, capability: string) => ['nodes', 'trust', nodeId, capability],
} as const;
