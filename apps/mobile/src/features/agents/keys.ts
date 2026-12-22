export const agentKeys = {
  sessions: ['agents', 'sessions'],
  session: (sessionId: string) => ['agents', 'session', sessionId],
  events: (sessionId: string) => ['agents', 'events', sessionId],
  approvals: ['agents', 'approvals'],
} as const;
