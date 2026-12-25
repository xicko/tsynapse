export function startDraft(fromSessionId?: string): string {
  return fromSessionId === undefined ? 'agent-start' : `agent-start/${fromSessionId}`;
}
