import type { Terminal } from '@tsynapse/api';
import { Platform } from 'react-native';

export const mostViews = Platform.OS === 'web' ? 8 : 3;

export type Pane = {
  readonly terminal: Terminal;
  readonly title: string;
  readonly ended: boolean;
};

export function showPanes(panes: readonly Pane[], terminals: readonly Terminal[]): readonly Pane[] {
  const newest = panes.slice(-terminals.length);
  if (terminals.every(({ id }, index) => newest[index]?.terminal.id === id)) return panes;
  const shown = terminals.map(
    (terminal) =>
      panes.find((pane) => pane.terminal.id === terminal.id) ?? {
        terminal,
        title: '',
        ended: false,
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

export function changePane(
  panes: readonly Pane[],
  terminalId: string,
  change: Partial<Pick<Pane, 'title' | 'ended'>>,
): readonly Pane[] {
  return panes.map((pane) => (pane.terminal.id === terminalId ? { ...pane, ...change } : pane));
}

export function dropPane(panes: readonly Pane[], terminalId: string): readonly Pane[] {
  return panes.filter(({ terminal }) => terminal.id !== terminalId);
}
