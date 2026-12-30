import type { AgentSession, NewAgentFolder } from '@tsynapse/api';

const shown = 5;

export function recentFolders(
  sessions: readonly AgentSession[],
  made: readonly NewAgentFolder[],
  nodeId: string,
): readonly string[] {
  const isHere = (one: { readonly nodeId: string }) => one.nodeId === nodeId;
  const used = sessions.filter(
    (session) => isHere(session) && session.state !== 'failed' && !session.question,
  );
  const directoriesOf = (all: readonly { readonly directory: string }[]) =>
    [...new Set(all.map(({ directory }) => directory))].slice(0, shown);
  return [...new Set([...directoriesOf(made.filter(isHere)), ...directoriesOf(used)])];
}
