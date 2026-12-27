import { t } from '@lingui/core/macro';
import type { Terminal, TmuxSession } from '@tsynapse/api';
import { Tabs, useIsFocused, useLocalSearchParams } from 'expo-router';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { ScrollView, type HostInstance } from 'react-native';
import { View, type TamaguiElement } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { showFailure } from '@/hub/show-failure';
import { titleWithConnection } from '@/navigation/connection-title';
import { useContentSize } from '@/navigation/layout-store';
import type { Direction } from '@/navigation/split/layout';
import { SplitView } from '@/navigation/split/split-view';
import { useTitleInPage } from '@/navigation/use-window-title';
import { QueryView } from '@/queries/query-view';

import { useLiveArgumentsStore } from './live-arguments';
import { TerminalPane } from './pane/terminal-pane';
import {
  arrangePanes,
  changePane,
  dropPane,
  markNews,
  seePanes,
  showPanes,
  type Pane,
} from './panes';
import { usePlaceName } from './places';
import { showInPage } from './shown-terminals';
import { useSplit } from './split/use-split';
import { shownTabs } from './tabs/shown-tabs';
import { tabAfter, tabBeside } from './tabs/tabs';
import { TerminalTabs } from './tabs/terminal-tabs';
import { useTerminalTabKeys } from './tabs/use-tab-keys';
import { useTabs } from './tabs/use-tabs';
import { TerminalChoices } from './terminal-choices';
import { askForFolder } from './terminal-folder-sheet';
import { TerminalActions, TerminalSelector } from './terminal-header';
import { TerminalKeeper } from './terminal-keeper';
import { showOptions } from './terminal-options-sheet';
import { likelySize } from './terminal-store';
import { chooseTerminal } from './terminals-sheet';
import { useTmuxSessions } from './tmux/tmux-queries';
import { sessionTitle } from './tmux/tmux-text';
import { useOpenTmux } from './tmux/use-open-tmux';
import { useNextTerminal } from './use-next-terminal';
import {
  useOpenTerminal,
  useRefreshTerminals,
  useTerminals,
  type OnComputer,
  type OnPhone,
} from './terminals-queries';
import { TerminalsShape } from './terminals-shape';

type NamedPane = Pick<Pane, 'terminal' | 'title'>;

const nameOfLine = (direction: Direction) =>
  direction === 'right' ? t`Width of the left terminals` : t`Height of the upper terminals`;

type TerminalsProps = {
  readonly terminals: readonly Terminal[];
  readonly activeId: string | undefined;
};

function Terminals({ terminals, activeId }: TerminalsProps) {
  const [panes, setPanes] = useState<readonly Pane[]>([]);
  const [leaving, setLeaving] = useState<string>();
  const [returns, setReturns] = useState(0);
  const selector = useRef<TamaguiElement>(null);
  const focusSelector = () => (selector.current as unknown as HostInstance | null)?.focus();
  const space = useContentSize();
  const nameOfPlace = usePlaceName();
  const wordsOf = useLiveArgumentsStore((state) => state.byTerminal);
  const open = useOpenTerminal();
  const refresh = useRefreshTerminals();
  const opening = open.isPending ? open.variables : undefined;
  const openingOn = opening && 'nodeId' in opening && !opening.tmux ? opening.nodeId : undefined;
  const isFocused = useIsFocused();
  const tmuxSessions = useTmuxSessions(isFocused);
  const { open: openTmux, openingId: openingTmux } = useOpenTmux();

  const isKnown = (id: string) =>
    terminals.some((terminal) => terminal.id === id) ||
    panes.some(({ terminal }) => terminal.id === id);
  const isThere = (id: string) => id !== leaving && isKnown(id);
  const split = useSplit({ activeId, isThere });
  const tabs = useTabs({ shown: split.shownIds.filter(isThere), isThere });
  const openNext = useNextTerminal();
  const latest = useRef(split);
  useEffect(() => {
    latest.current = split;
  });
  if (leaving !== undefined && leaving !== activeId) setLeaving(undefined);
  const wanted = [...split.shownIds.filter((id) => id !== activeId), activeId].flatMap(
    (shownId) => terminals.find(({ id }) => id === shownId && id !== leaving) ?? [],
  );
  const next = seePanes(showPanes(panes, wanted), split.shownIds);
  if (next !== panes) setPanes(next);
  const active = next.find(({ terminal }) => terminal.id === activeId);
  const { viewed, kept } = arrangePanes(next);
  const titles = Object.fromEntries(next.map(({ terminal, title }) => [terminal.id, title]));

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

  const noteNews = (terminalId: string) => {
    if (latest.current.shownIds.includes(terminalId)) return;
    setPanes((current) => markNews(current, terminalId));
  };

  const markEnded = (terminalId: string) => {
    setPanes((current) => changePane(current, terminalId, { ended: true }));
    refresh();
  };

  const openAt = (where: OnComputer | OnPhone, direction?: Direction) =>
    open.mutate(
      { ...where, ...likelySize(space) },
      {
        onSuccess: ({ id }) => place(id, direction),
        onError: (error) =>
          showFailure(t`Could not open a terminal on ${{ computer: nameOfPlace(where) }}`, error),
      },
    );
  const openOn = (nodeId: string, direction?: Direction) => openAt({ nodeId }, direction);

  const placeAgain = ({
    id,
    nodeId,
    deviceId,
    tmux,
  }: Terminal): OnComputer | OnPhone | undefined => {
    if (tmux) return { nodeId, tmux: { sessionId: tmux.sessionId } };
    if (!deviceId) return { nodeId };
    const words = wordsOf[id];
    return words && { deviceId, words };
  };

  const placeBeside = ({ nodeId, directory }: Terminal): OnComputer => ({
    nodeId,
    ...(directory ? { directory } : {}),
  });

  const showTmux = async (session: TmuxSession, direction?: Direction) => {
    const terminalId = await openTmux({ session });
    if (terminalId !== undefined) place(terminalId, direction);
  };

  const returnToTerminal = () => setReturns((count) => count + 1);

  const openInFolder = async (nodeId: string, direction?: Direction) => {
    const onOpened = (id: string) => place(id, direction);
    await askForFolder({ nodeId, computer: nameOfPlace({ nodeId }), onOpened });
    returnToTerminal();
  };

  const choose = async (direction?: Direction) => {
    const choice = await chooseTerminal({ activeId, titles });
    if (choice?.kind === 'show') place(choice.terminalId, direction);
    else if (choice?.kind === 'closed') leave(choice.terminalId);
    else if (choice?.kind === 'open') openOn(choice.nodeId, direction);
    else if (choice?.kind === 'tmux') void showTmux(choice.session, direction);
    if (choice?.kind === 'folder') await openInFolder(choice.nodeId, direction);
    else returnToTerminal();
  };

  const showActiveOptions = async ({ terminal }: Pane) => {
    const computer = nameOfPlace(terminal);
    if ((await showOptions({ terminalId: terminal.id, computer })) === 'closed') leave(terminal.id);
    returnToTerminal();
  };

  const nameOf = ({ terminal, title }: NamedPane) =>
    [
      nameOfPlace(terminal),
      terminal.tmux ? sessionTitle(terminal.tmux) : '',
      title || (terminal.deviceId ? terminal.running : ''),
    ]
      .filter(Boolean)
      .join(' · ');
  useTitleInPage(active && nameOf(active));
  const nameBeside = (pane: NamedPane) =>
    [nameOf(pane), !pane.title && !pane.terminal.tmux && pane.terminal.directory]
      .filter(Boolean)
      .join(' · ');

  const hasHiddenTab =
    active !== undefined && split.isWide && tabs.ids.some((id) => !split.shownIds.includes(id));
  useTerminalTabKeys({
    enabled: isFocused && split.isWide && active !== undefined,
    onStep: (step) => {
      const id = tabAfter(tabs.ids, activeId, step);
      if (id !== undefined && id !== activeId) place(id);
    },
    onClose: () => {
      if (activeId !== undefined) leave(activeId);
    },
  });

  return (
    <>
      <Tabs.Screen
        options={
          active
            ? {
                headerTitle: () => (
                  <TerminalSelector
                    ref={selector}
                    name={
                      opening ? t`Opening on ${{ name: nameOfPlace(opening) }}…` : nameOf(active)
                    }
                    onPress={() => void choose()}
                  />
                ),
                headerRight: () => (
                  <TerminalActions
                    split={split}
                    here={nameOfPlace({ nodeId: active.terminal.nodeId })}
                    others={terminals
                      .filter(({ id, ended }) => !ended && !split.shownIds.includes(id))
                      .map((terminal) => ({
                        id: terminal.id,
                        name: nameBeside({
                          terminal,
                          title: titles[terminal.id] ?? '',
                        }),
                      }))}
                    keysWork={isFocused}
                    onNew={(direction) => openAt(placeBeside(active.terminal), direction)}
                    onElsewhere={(direction) => void choose(direction)}
                    onOptions={() => void showActiveOptions(active)}
                  />
                ),
              }
            : { headerTitle: titleWithConnection, headerRight: undefined }
        }
      />
      {active ? null : (
        <ScrollView contentContainerStyle={{ paddingTop: pageEdge, paddingBottom: spaceBelow }}>
          <PageColumn kind="text">
            <TerminalChoices
              terminals={terminals}
              titles={titles}
              openingOn={openingOn}
              here={isFocused}
              tmuxSessions={tmuxSessions}
              openingTmux={openingTmux}
              onShow={(id) => place(id)}
              onClosed={leave}
              onOpen={(nodeId) => openOn(nodeId)}
              onChooseFolder={(nodeId) => void openInFolder(nodeId)}
              onOpenTmux={(session) => void showTmux(session)}
            />
          </PageColumn>
        </ScrollView>
      )}
      {kept.map(({ terminal: { id } }) => (
        <TerminalKeeper
          key={id}
          terminalId={id}
          onNews={() => noteNews(id)}
          onEnd={() => markEnded(id)}
        />
      ))}
      {hasHiddenTab ? (
        <TerminalTabs
          tabs={shownTabs(tabs.ids, { terminals, panes: next, nameOfPlace })}
          activeId={activeId}
          onShow={(id) => {
            place(id);
            returnToTerminal();
          }}
          onClose={(id) => {
            leave(id);
            returnToTerminal();
          }}
          onNew={() => void openNext()}
        />
      ) : null}
      <SplitView
        split={split}
        panes={viewed}
        idOf={({ terminal }) => terminal.id}
        nameOf={nameBeside}
        nameOfLine={nameOfLine}
        hides={(name) => t`Hide ${name}. It runs on`}
      >
        {(pane) => {
          const { id } = pane.terminal;
          const again = placeAgain(pane.terminal);
          const terminal = terminals.find((known) => known.id === id) ?? pane.terminal;
          return (
            <TerminalPane
              terminal={terminal}
              computer={nameOfPlace(pane.terminal)}
              shown={split.shownIds.includes(id)}
              active={pane === active}
              returns={returns}
              onTitle={(title) => setPanes((current) => changePane(current, id, { title }))}
              onNews={() => noteNews(id)}
              onEnd={() => markEnded(id)}
              onReplace={again && (() => openAt(again))}
              onLeave={() => leave(id)}
              onFocusOut={focusSelector}
            />
          );
        }}
      </SplitView>
    </>
  );
}

export function TerminalScreen() {
  const { id } = useLocalSearchParams<{ id?: string }>();
  const { data, error, dataUpdatedAt, refetch } = useTerminals(useIsFocused());
  const showsTerminal = data !== undefined && id !== undefined;
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{ data, dataUpdatedAt, refetch, error: showsTerminal ? null : error }}
        loading={t`Looking for your terminals…`}
        shape={<TerminalsShape />}
        failed={t`Could not load your terminals`}
      >
        {(terminals) => <Terminals terminals={terminals} activeId={id} />}
      </QueryView>
    </View>
  );
}
