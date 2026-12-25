import type { Terminal, TerminalList } from '@tsynapse/api';

export function withTerminal(list: TerminalList | undefined, changed: Terminal): TerminalList {
  const items = list?.items ?? [];
  return items.some(({ id }) => id === changed.id)
    ? { items: items.map((item) => (item.id === changed.id ? changed : item)) }
    : { items: [...items, changed] };
}
