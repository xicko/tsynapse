import { Platform } from 'react-native';

import type { OpenTerminal } from './here/shells-here';

export const mostViews = Platform.OS === 'web' ? 8 : 3;

export type Pane = {
  readonly terminal: OpenTerminal;
  readonly title: string;
  readonly ended: boolean;
  readonly hasNews: boolean;
};

export function showPanes(
  panes: readonly Pane[],
  terminals: readonly OpenTerminal[],
): readonly Pane[] {
  const newest = panes.slice(-terminals.length);
  if (terminals.every(({ id }, index) => newest[index]?.terminal.id === id)) return panes;
  const shown = terminals.map(
    (terminal) =>
      panes.find((pane) => pane.terminal.id === terminal.id) ?? {
        terminal,
        title: '',
        ended: false,
        hasNews: false,
      },
  );
  return [...panes.filter((pane) => !pane.ended && !shown.includes(pane)), ...shown];
}

export function arrangePanes(panes: readonly Pane[]) {
  const inStableOrder = (some: readonly Pane[]) =>
    [...some].sort((a, b) => a.terminal.id.localeCompare(b.terminal.id));
  return {
    viewed: inStableOrder(panes.slice(-mostViews)),
    kept: inStableOrder(panes.slice(0, -mostViews)),
  };
}

export function seePanes(panes: readonly Pane[], shownIds: readonly string[]): readonly Pane[] {
  const isSeen = ({ terminal, hasNews }: Pane) => hasNews && shownIds.includes(terminal.id);
  return panes.some(isSeen)
    ? panes.map((pane) => (isSeen(pane) ? { ...pane, hasNews: false } : pane))
    : panes;
}

export function markNews(panes: readonly Pane[], terminalId: string): readonly Pane[] {
  const isNew = panes.some(({ terminal, hasNews }) => terminal.id === terminalId && !hasNews);
  return isNew ? changePane(panes, terminalId, { hasNews: true }) : panes;
}

export function changePane(
  panes: readonly Pane[],
  terminalId: string,
  change: Partial<Omit<Pane, 'terminal'>>,
): readonly Pane[] {
  return panes.map((pane) => (pane.terminal.id === terminalId ? { ...pane, ...change } : pane));
}

export function dropPane(panes: readonly Pane[], terminalId: string): readonly Pane[] {
  return panes.filter(({ terminal }) => terminal.id !== terminalId);
}
