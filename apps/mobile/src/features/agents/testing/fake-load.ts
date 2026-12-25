import type { ComputerLoad } from '@tsynapse/api';

export const gigabyte = 1024 ** 3;

export const loadOf = (nodeId: string, fields: Partial<ComputerLoad> = {}): ComputerLoad => ({
  nodeId,
  measuredAt: new Date().toISOString(),
  seconds: 3,
  processor: { count: 16, agents: 0, others: 12 },
  memory: { total: 16 * gigabyte, agents: 0, others: 6 * gigabyte },
  sessions: [],
  ...fields,
});
