import { folderName } from '@/features/agents/names';

import type { OpenTerminal } from '../here/shells-here';
import type { Pane } from '../panes';
import { sessionTitle } from '../tmux/tmux-text';

import type { Tabs } from './tabs';
import type { TerminalTab } from './terminal-tabs';

type Known = {
  readonly terminals: readonly OpenTerminal[];
  readonly panes: readonly Pane[];
  readonly nameOfPlace: (terminal: OpenTerminal) => string;
};

export function shownTabs(ids: Tabs, { terminals, panes, nameOfPlace }: Known): TerminalTab[] {
  const found = ids.flatMap((id) => {
    const pane = panes.find(({ terminal }) => terminal.id === id);
    const terminal = terminals.find((known) => known.id === id) ?? pane?.terminal;
    return terminal ? [{ terminal, pane, place: nameOfPlace(terminal) }] : [];
  });
  const isOnePlace = new Set(found.map(({ place }) => place)).size === 1;
  return found.map(({ terminal, pane, place }) => {
    const { id, tmux, running, directory, ended = false } = terminal;
    const words = [
      isOnePlace ? '' : place,
      tmux ? sessionTitle(tmux) : '',
      pane?.title || running || (tmux || !directory ? '' : folderName(directory)),
    ];
    return {
      id,
      name: words.filter(Boolean).join(' · ') || place,
      hasNews: pane?.hasNews ?? false,
      ended: pane?.ended || ended,
    };
  });
}
