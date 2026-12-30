import { t } from '@lingui/core/macro';
import { Tabs, useIsFocused, useLocalSearchParams } from 'expo-router';
import { useRef, useState } from 'react';
import { ScrollView } from 'react-native';
import { View, type TamaguiElement } from 'tamagui';

import { giveFocus } from '@/components/give-focus';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useNewKey } from '@/keyboard/use-new-key';
import { titleWithConnection } from '@/navigation/connection-title';
import type { Direction } from '@/navigation/split/layout';
import { SplitView } from '@/navigation/split/split-view';
import { useTitleInPage } from '@/navigation/use-window-title';
import { QueryView } from '@/queries/query-view';

import type { OpenTerminal } from './here/shells-here';
import { useLiveArgumentsStore } from './live-arguments';
import {
  besideIt,
  nameBeside,
  nameOfPane,
  placeId,
  samePlace,
  shellOf,
  type NamedPane,
} from './pane-places';
import { TerminalPane } from './pane/terminal-pane';
import type { Pane } from './panes';
import { usePlaceName } from './places';
import { shownTabs } from './tabs/shown-tabs';
import { tabAfter } from './tabs/tabs';
import { TerminalTabs } from './tabs/terminal-tabs';
import { useTerminalTabKeys } from './tabs/use-tab-keys';
import { TerminalChoices } from './terminal-choices';
import { TerminalActions, TerminalSelector } from './terminal-header';
import { TerminalKeeper } from './terminal-keeper';
import { useAllTerminals } from './terminals-queries';
import { TerminalsShape } from './terminals-shape';
import { useTmuxSessions } from './tmux/tmux-queries';
import { useNextTerminal } from './use-next-terminal';
import { useOpenings } from './use-openings';
import { useShownPanes } from './use-shown-panes';

const nameOfLine = (direction: Direction) =>
  direction === 'right' ? t`Width of the left terminals` : t`Height of the upper terminals`;

type TerminalsProps = {
  readonly terminals: readonly OpenTerminal[];
  readonly activeId: string | undefined;
};

function Terminals({ terminals, activeId }: TerminalsProps) {
  const [returns, setReturns] = useState(0);
  const returnToTerminal = () => setReturns((count) => count + 1);
  const selector = useRef<TamaguiElement>(null);
  const focusSelector = () => giveFocus(selector.current);
  const isFocused = useIsFocused();
  const nameOfPlace = usePlaceName();
  const wordsOf = useLiveArgumentsStore((state) => state.byTerminal);
  const tmuxSessions = useTmuxSessions(isFocused);
  const openNext = useNextTerminal();
  useNewKey(() => void openNext());
  const shown = useShownPanes(terminals, activeId);
  const { active, titles, split, tabIds, place, leave } = shown;
  const openings = useOpenings({ activeId, shown, onReturn: returnToTerminal });
  const { opening, openAt } = openings;
  const openingOn = opening && placeId(opening);

  const nameOf = (pane: NamedPane) => nameOfPane(nameOfPlace(pane.terminal), pane);
  const longNameOf = (pane: NamedPane) => nameBeside(nameOfPlace(pane.terminal), pane);
  useTitleInPage(active && nameOf(active));

  const hasHiddenTab =
    active !== undefined && split.isWide && tabIds.some((id) => !split.shownIds.includes(id));
  useTerminalTabKeys({
    enabled: isFocused && split.isWide && active !== undefined,
    onStep: (step) => {
      const id = tabAfter(tabIds, activeId, step);
      if (id !== undefined && id !== activeId) place(id);
    },
    onClose: () => {
      if (activeId !== undefined) leave(activeId);
    },
  });

  const headerOf = (pane: Pane) => ({
    headerTitle: () => (
      <TerminalSelector
        ref={selector}
        name={opening ? t`Opening on ${{ name: nameOfPlace(opening) }}…` : nameOf(pane)}
        onPress={() => void openings.choose()}
      />
    ),
    headerRight: () => (
      <TerminalActions
        split={split}
        here={nameOfPlace(pane.terminal)}
        others={terminals
          .filter(({ id, ended }) => !ended && !split.shownIds.includes(id))
          .map((terminal) => ({
            id: terminal.id,
            name: longNameOf({ terminal, title: titles[terminal.id] ?? '' }),
          }))}
        keysWork={isFocused}
        onNew={(direction) => void openAt(besideIt(pane.terminal), direction)}
        onElsewhere={(direction) => void openings.choose(direction)}
        onOptions={() => void openings.showOptionsOf(pane)}
      />
    ),
  });

  const drawPane = (pane: Pane) => {
    const { id } = pane.terminal;
    const again = samePlace(pane.terminal, wordsOf[id]);
    return (
      <TerminalPane
        terminal={terminals.find((known) => known.id === id) ?? pane.terminal}
        computer={nameOfPlace(pane.terminal)}
        shown={split.shownIds.includes(id)}
        active={pane === active}
        returns={returns}
        onTitle={(title) => shown.rename(id, title)}
        onNews={() => shown.noteNews(id)}
        onEnd={() => shown.markEnded(id)}
        onReplace={again && (() => void openAt(again))}
        onLeave={() => leave(id)}
        onFocusOut={focusSelector}
      />
    );
  };

  return (
    <>
      <Tabs.Screen
        options={
          active ? headerOf(active) : { headerTitle: titleWithConnection, headerRight: undefined }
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
              openingTmux={openings.openingTmux}
              onShow={(id) => place(id)}
              onClosed={leave}
              onOpen={(nodeId) => void openAt({ nodeId })}
              onChooseFolder={(nodeId) => void openings.openInFolder(nodeId)}
              onOpenHere={(on) => void openAt(on)}
              onOpenPhone={(deviceId) => void openAt(shellOf(deviceId))}
              onOpenTmux={(session) => void openings.showTmux(session)}
            />
          </PageColumn>
        </ScrollView>
      )}
      {shown.kept.map(({ terminal }) => (
        <TerminalKeeper
          key={terminal.id}
          terminal={terminal}
          onNews={() => shown.noteNews(terminal.id)}
          onEnd={() => shown.markEnded(terminal.id)}
        />
      ))}
      {hasHiddenTab ? (
        <TerminalTabs
          tabs={shownTabs(tabIds, { terminals, panes: shown.panes, nameOfPlace })}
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
        panes={shown.viewed}
        idOf={({ terminal }) => terminal.id}
        nameOf={longNameOf}
        nameOfLine={nameOfLine}
        hides={(name) => t`Hide ${name}. It runs on`}
      >
        {drawPane}
      </SplitView>
    </>
  );
}

export function TerminalScreen() {
  const { id } = useLocalSearchParams<{ id?: string }>();
  const { data, error, dataUpdatedAt, refetch } = useAllTerminals(useIsFocused());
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
