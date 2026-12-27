export function startOnPullDraft(projectId: string, number: number): string {
  return `agent-start/pull/${projectId}/${number}`;
}

export function startDraft(fromSessionId?: string): string {
  return fromSessionId === undefined ? 'agent-start' : `agent-start/${fromSessionId}`;
}
