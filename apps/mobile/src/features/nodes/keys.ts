export const nodeKeys = {
  list: ['nodes', 'list'],
  trust: (nodeId: string, capability: string) => ['nodes', 'trust', nodeId, capability],
} as const;
