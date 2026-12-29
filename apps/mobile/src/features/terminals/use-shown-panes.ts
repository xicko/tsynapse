import { useIsFocused } from 'expo-router';
import { useEffect, useEffectEvent, useRef, useState } from 'react';

import type { Direction } from '@/navigation/split/layout';

import type { OpenTerminal } from './here/shells-here';
import {
  arrangePanes,
  changePane,
  dropPane,
  markNews,
  seePanes,
  showPanes,
  type Pane,
} from './panes';
import { showInPage } from './shown-terminals';
import { useSplit } from './split/use-split';
import { tabBeside } from './tabs/tabs';
import { useTabs } from './tabs/use-tabs';
import { useRefreshTerminals } from './terminals-queries';

export function useShownPanes(terminals: readonly OpenTerminal[], activeId: string | undefined) {
  const [known, setPanes] = useState<readonly Pane[]>([]);
  const [leaving, setLeaving] = useState<string>();
  const refresh = useRefreshTerminals();
  const isFocused = useIsFocused();

  const isKnown = (id: string) =>
    terminals.some((terminal) => terminal.id === id) ||
    known.some(({ terminal }) => terminal.id === id);
  const isThere = (id: string) => id !== leaving && isKnown(id);
  const split = useSplit({ activeId, isThere });
  const tabs = useTabs({ shown: split.shownIds.filter(isThere), isThere });
  const latest = useRef(split);
  useEffect(() => {
    latest.current = split;
  });
  if (leaving !== undefined && leaving !== activeId) setLeaving(undefined);

  const wanted = [...split.shownIds.filter((id) => id !== activeId), activeId].flatMap(
    (shownId) => terminals.find(({ id }) => id === shownId && id !== leaving) ?? [],
  );
  const panes = seePanes(showPanes(known, wanted), split.shownIds);
  if (panes !== known) setPanes(panes);

  const place = (id: string, direction?: Direction) => {
    if (direction) latest.current.add(id, direction);
    else latest.current.show(id);
  };
  const showHere = useEffectEvent((id: string) => place(id));
  useEffect(() => (isFocused ? showInPage((id) => showHere(id)) : undefined), [isFocused]);

  const leave = (terminalId: string) => {
    setPanes((current) => dropPane(current, terminalId));
    tabs.close(terminalId);
    const { isWide, isDivided, holds, show, leave: hide } = latest.current;
    if (!holds(terminalId)) return;
    if (terminalId === activeId) setLeaving(terminalId);
    const beside = isWide && !isDivided ? tabBeside(tabs.ids, terminalId) : undefined;
    if (beside) show(beside);
    else hide(terminalId);
  };

  return {
    panes,
    ...arrangePanes(panes),
    active: panes.find(({ terminal }) => terminal.id === activeId),
    titles: Object.fromEntries(panes.map(({ terminal, title }) => [terminal.id, title])),
    split,
    tabIds: tabs.ids,
    place,
    leave,
    rename: (terminalId: string, title: string) =>
      setPanes((current) => changePane(current, terminalId, { title })),
    noteNews: (terminalId: string) => {
      if (latest.current.shownIds.includes(terminalId)) return;
      setPanes((current) => markNews(current, terminalId));
    },
    markEnded: (terminalId: string) => {
      setPanes((current) => changePane(current, terminalId, { ended: true }));
      refresh();
    },
  };
}

export type ShownPanes = ReturnType<typeof useShownPanes>;
