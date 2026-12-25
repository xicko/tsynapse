import type { Terminal, TmuxSession } from '@tsynapse/api';
import { ChevronDown, Settings2 } from '@tamagui/lucide-icons';
import { Button, HeaderButton } from '@tsynapse/ui';
import { Tabs, useIsFocused, useLocalSearchParams, useNavigation } from 'expo-router';
import { useRef, useState, type Ref } from 'react';
import { ScrollView, type HostInstance } from 'react-native';
import { Text, View, XStack, type TamaguiElement } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { useLiveArguments } from './live-arguments';
import { TerminalPane } from './pane/terminal-pane';
import { arrangePanes, changePane, dropPane, showPane, type Pane } from './panes';
import { usePlaceName } from './places';
import { TerminalChoices } from './terminal-choices';
import { askForFolder } from './terminal-folder-sheet';
import { TerminalKeeper } from './terminal-keeper';
import { showOptions } from './terminal-options-sheet';
import { likelySize } from './terminal-store';
import { chooseTerminal } from './terminals-sheet';
import { useTmuxSessions } from './tmux/tmux-queries';
import { sessionTitle } from './tmux/tmux-text';
import { useOpenTmux } from './tmux/use-open-tmux';
import {
  useOpenTerminal,
  useRefreshTerminals,
  useTerminals,
  type OnComputer,
  type OnPhone,
} from './terminals-queries';

type SelectorProps = {
  readonly ref: Ref<TamaguiElement>;
  readonly name: string;
  readonly onPress: () => void;
};

function TerminalSelector({ ref, name, onPress }: SelectorProps) {
  return (
    <Button
      ref={ref}
      look="ghost"
      height={44}
      px="$3"
      maxW="100%"
      aria-label={`Terminal: ${name}`}
      onPress={onPress}
    >
      <XStack items="center" gap="$2" maxW="100%">
        <Text shrink={1} fontWeight="600" numberOfLines={1}>
          {name}
        </Text>
        <View shrink={0}>
          <ChevronDown size={16} />
        </View>
      </XStack>
    </Button>
  );
}

type TerminalRoute = {
  readonly setParams: (params: { readonly id: string | undefined }) => void;
};

type TerminalsProps = {
  readonly terminals: readonly Terminal[];
  readonly activeId: string | undefined;
};

function Terminals({ terminals, activeId }: TerminalsProps) {
  const route = useNavigation<TerminalRoute>();
  const [panes, setPanes] = useState<readonly Pane[]>([]);
  const [leaving, setLeaving] = useState<string>();
  const [returns, setReturns] = useState(0);
  const selector = useRef<TamaguiElement>(null);
  const focusSelector = () => (selector.current as unknown as HostInstance | null)?.focus();
  const space = useContentSize();
  const nameOfPlace = usePlaceName();
  const wordsOf = useLiveArguments((state) => state.byTerminal);
  const open = useOpenTerminal();
  const refresh = useRefreshTerminals();
  const opening = open.isPending ? open.variables : undefined;
  const openingOn = opening && 'nodeId' in opening && !opening.tmux ? opening.nodeId : undefined;
  const isFocused = useIsFocused();
  const tmuxSessions = useTmuxSessions(isFocused);
  const { open: openTmux, openingId: openingTmux } = useOpenTmux();

  if (leaving !== undefined && leaving !== activeId) setLeaving(undefined);
  const wanted = terminals.find(({ id }) => id === activeId && id !== leaving);
  const next = wanted ? showPane(panes, wanted) : panes;
  if (next !== panes) setPanes(next);
  const active = next.find(({ terminal }) => terminal.id === activeId);
  const { viewed, kept } = arrangePanes(next);
  const titles = Object.fromEntries(next.map(({ terminal, title }) => [terminal.id, title]));

  const showTerminal = (id: string | undefined) => route.setParams({ id });

  const leave = (terminalId: string) => {
    setPanes((current) => dropPane(current, terminalId));
    if (terminalId !== activeId) return;
    setLeaving(terminalId);
    showTerminal(undefined);
  };

  const markEnded = (terminalId: string) => {
    setPanes((current) => changePane(current, terminalId, { ended: true }));
    refresh();
  };

  const openAt = (place: OnComputer | OnPhone) =>
    open.mutate(
      { ...place, ...likelySize(space) },
      {
        onSuccess: ({ id }) => showTerminal(id),
        onError: (error) =>
          showFailure(`Could not open a terminal on ${nameOfPlace(place)}`, error),
      },
    );
  const openOn = (nodeId: string) => openAt({ nodeId });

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

  const showTmux = async (session: TmuxSession) => {
    const terminalId = await openTmux({ session });
    if (terminalId !== undefined) showTerminal(terminalId);
  };

  const returnToTerminal = () => setReturns((count) => count + 1);

  const openInFolder = async (nodeId: string) => {
    await askForFolder({ nodeId, computer: nameOfPlace({ nodeId }), onOpened: showTerminal });
    returnToTerminal();
  };

  const choose = async () => {
    const choice = await chooseTerminal({ activeId, titles });
    if (choice?.kind === 'show') showTerminal(choice.terminalId);
    else if (choice?.kind === 'closed') leave(choice.terminalId);
    else if (choice?.kind === 'open') openOn(choice.nodeId);
    else if (choice?.kind === 'tmux') void showTmux(choice.session);
    if (choice?.kind === 'folder') await openInFolder(choice.nodeId);
    else returnToTerminal();
  };

  const showActiveOptions = async ({ terminal }: Pane) => {
    const computer = nameOfPlace(terminal);
    if ((await showOptions({ terminalId: terminal.id, computer })) === 'closed') leave(terminal.id);
    returnToTerminal();
  };

  const nameOf = ({ terminal, title }: Pane) =>
    [
      nameOfPlace(terminal),
      terminal.tmux ? sessionTitle(terminal.tmux) : '',
      title || (terminal.deviceId ? terminal.running : ''),
    ]
      .filter(Boolean)
      .join(' · ');

  return (
    <>
      <Tabs.Screen
        options={
          active
            ? {
                headerTitle: () => (
                  <TerminalSelector
                    ref={selector}
                    name={opening ? `Opening on ${nameOfPlace(opening)}…` : nameOf(active)}
                    onPress={() => void choose()}
                  />
                ),
                headerRight: () => (
                  <HeaderButton
                    label="Terminal options"
                    icon={Settings2}
                    onPress={() => void showActiveOptions(active)}
                  />
                ),
              }
            : { headerTitle: undefined, headerRight: undefined }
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
              onShow={showTerminal}
              onClosed={leave}
              onOpen={openOn}
              onChooseFolder={(nodeId) => void openInFolder(nodeId)}
              onOpenTmux={(session) => void showTmux(session)}
            />
          </PageColumn>
        </ScrollView>
      )}
      {kept.map(({ terminal: { id } }) => (
        <TerminalKeeper key={id} terminalId={id} onEnd={() => markEnded(id)} />
      ))}
      {viewed.map((pane) => {
        const { id } = pane.terminal;
        const again = placeAgain(pane.terminal);
        const terminal = terminals.find((known) => known.id === id) ?? pane.terminal;
        return (
          <TerminalPane
            key={id}
            terminal={terminal}
            computer={nameOfPlace(pane.terminal)}
            shown={pane === active}
            returns={returns}
            onTitle={(title) => setPanes((current) => changePane(current, id, { title }))}
            onEnd={() => markEnded(id)}
            onReplace={again && (() => openAt(again))}
            onLeave={() => leave(id)}
            onFocusOut={focusSelector}
          />
        );
      })}
    </>
  );
}

export function TerminalScreen() {
  const { id } = useLocalSearchParams<{ id?: string }>();
  const { data, error, refetch } = useTerminals(useIsFocused());
  const showsTerminal = data !== undefined && id !== undefined;
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{ data, refetch, error: showsTerminal ? null : error }}
        loading="Looking for your terminals…"
        failed="Could not load your terminals"
      >
        {(terminals) => <Terminals terminals={terminals} activeId={id} />}
      </QueryView>
    </View>
  );
}
