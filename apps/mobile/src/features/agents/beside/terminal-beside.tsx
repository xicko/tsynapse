import type { AgentSession, Terminal } from '@tsynapse/api';
import { Maximize2 } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { useRef, useState } from 'react';
import type { HostInstance } from 'react-native';
import { View, YStack, type TamaguiElement } from 'tamagui';

import { TerminalPane } from '@/features/terminals/pane/terminal-pane';
import { usePlaceName } from '@/features/terminals/places';
import { useRefreshTerminals, useTerminals } from '@/features/terminals/terminals-queries';
import { openOnTab } from '@/navigation/places';
import { PanelHead } from '@/navigation/side-panel/panel-head';
import { QueryView } from '@/queries/query-view';

import { closeBeside } from '../open-agent';
import { useSession } from '../sessions/session-queries';

import { useSessionTerminal } from './use-session-terminal';

type ShownTerminalProps = {
  readonly session: AgentSession;
  readonly terminalId: string;
  readonly terminals: readonly Terminal[];
};

function ShownTerminal({ session, terminalId, terminals }: ShownTerminalProps) {
  const found = terminals.find(({ id }) => id === terminalId);
  const [kept, setKept] = useState(found);
  if (found && found !== kept) setKept(found);
  const terminal = found ?? kept;
  const [title, setTitle] = useState('');
  const isFocused = useIsFocused();
  const refresh = useRefreshTerminals();
  const nameOfPlace = usePlaceName();
  const { isOffered, isPending, openNew } = useSessionTerminal(session);
  const closeButton = useRef<TamaguiElement>(null);
  const close = () => closeBeside(session.id);
  const openAlone = () => {
    close();
    openOnTab({ pathname: '/terminal', params: { id: terminalId } });
  };
  const computer = nameOfPlace(terminal ?? session);
  return (
    <>
      <PanelHead
        title={title || `Terminal on ${computer}`}
        what="the terminal"
        back="Back to the agent"
        closeRef={closeButton}
        onClose={close}
      >
        {terminal ? (
          <Button
            look="ghost"
            width={44}
            height={44}
            p={0}
            aria-label="Open the terminal on its own page"
            icon={<Maximize2 size={18} />}
            onPress={openAlone}
          />
        ) : null}
      </PanelHead>
      {terminal ? (
        <TerminalPane
          terminal={terminal}
          computer={computer}
          shown={isFocused}
          active={isFocused}
          returns={0}
          onTitle={setTitle}
          onEnd={refresh}
          onReplace={isOffered ? openNew : undefined}
          onLeave={close}
          onFocusOut={() => (closeButton.current as unknown as HostInstance | null)?.focus()}
        />
      ) : (
        <YStack flex={1} items="center" gap="$3">
          <EmptyState
            title="This terminal is gone"
            message="It was closed, or its computer started again."
          />
          {isOffered ? (
            <Button look="outline" busy={isPending} onPress={openNew}>
              Open a new one
            </Button>
          ) : null}
        </YStack>
      )}
    </>
  );
}

type TerminalBesideProps = { readonly sessionId: string; readonly terminalId: string };

export function TerminalBeside({ sessionId, terminalId }: TerminalBesideProps) {
  const session = useSession(sessionId).data;
  const { data, error, refetch } = useTerminals(useIsFocused());
  return (
    <View flex={1} bg="$background">
      {session && data ? (
        <ShownTerminal session={session} terminalId={terminalId} terminals={data} />
      ) : (
        <>
          <PanelHead
            title="Terminal"
            what="the terminal"
            back="Back to the agent"
            onClose={() => closeBeside(sessionId)}
          />
          <QueryView
            query={{ data: undefined, error, refetch }}
            loading="Looking for the terminal…"
            failed="Could not load the terminal"
          >
            {() => null}
          </QueryView>
        </>
      )}
    </View>
  );
}
