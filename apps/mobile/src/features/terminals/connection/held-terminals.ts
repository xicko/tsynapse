import type { TerminalConnection } from './terminal-connection';

const held = new Set<TerminalConnection>();

export function holdTerminal(connection: TerminalConnection): () => void {
  held.add(connection);
  return () => {
    held.delete(connection);
  };
}

export function holdsTerminal(): boolean {
  return Array.from(held).some((connection) =>
    ['connecting', 'open', 'waiting'].includes(connection.getState().kind),
  );
}
