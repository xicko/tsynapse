export const agentKeys = {
  sessions: ['agents', 'sessions'],
  runningSessions: ['agents', 'sessions', 'running'],
  recentSessions: ['agents', 'sessions', 'recent'],
  session: (sessionId: string) => ['agents', 'session', sessionId],
  events: (sessionId: string) => ['agents', 'events', sessionId],
  earlierEvents: (sessionId: string, before: number) => [
    'agents',
    'earlier-events',
    sessionId,
    before,
  ],
  approvals: ['agents', 'approvals'],
  waitingApprovals: ['agents', 'approvals', 'waiting'],
  approval: (approvalId: string) => ['agents', 'approvals', 'one', approvalId],
  providers: ['agents', 'providers'],
  deviceNames: ['agents', 'device-names'],
} as const;
