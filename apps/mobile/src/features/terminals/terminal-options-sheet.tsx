import type { Terminal } from '@tsynapse/api';
import { AArrowDown, AArrowUp, LogOut, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Button, IconButton, Section, SwitchRow } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { canDetectScreenReader } from './pane/use-screen-reader';
import { canDivide } from './split/can-divide';
import { confirmClose } from './terminal-row';
import { largestText, smallestText, useTerminalStore } from './terminal-store';
import { useCloseTerminal, useTerminals } from './terminals-queries';
import { confirmEnd } from './tmux/confirm-end';
import { useEndTmux, useTmuxSessions } from './tmux/tmux-queries';
import { sessionTitle } from './tmux/tmux-text';
import { usesTouch } from './uses-touch';

const sheetId = 'terminal-options-sheet';

type OptionsRequest = { readonly terminalId: string; readonly computer: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'terminal-options-sheet': SheetDefinition<{
      payload: OptionsRequest;
      returnValue: 'closed' | undefined;
    }>;
  }
}

export function showOptions(request: OptionsRequest): Promise<'closed' | undefined> {
  return openSheet(sheetId, request);
}

function TextSize() {
  const textSize = useTerminalStore((state) => state.textSize);
  const setTextSize = useTerminalStore((state) => state.setTextSize);
  return (
    <Section label="Text size">
      <XStack gap="$3" items="center">
        <IconButton
          look="secondary"
          icon={AArrowDown}
          label="Smaller text"
          disabled={textSize <= smallestText}
          onPress={() => setTextSize(textSize - 1)}
        />
        <Text role="status" aria-label={`Text size ${textSize}`} minW="$6" text="center">
          {textSize}
        </Text>
        <IconButton
          look="secondary"
          icon={AArrowUp}
          label="Larger text"
          disabled={textSize >= largestText}
          onPress={() => setTextSize(textSize + 1)}
        />
      </XStack>
    </Section>
  );
}

function ScreenReader() {
  const screenReader = useTerminalStore((state) => state.screenReader);
  const setScreenReader = useTerminalStore((state) => state.setScreenReader);
  return (
    <Section label="Read the output to a screen reader">
      <SwitchRow
        label="Read the output to a screen reader"
        value={screenReader}
        onChange={setScreenReader}
      />
    </Section>
  );
}

function NewTerminals() {
  const outlivesNode = useTerminalStore((state) => state.outlivesNode);
  const setOutlivesNode = useTerminalStore((state) => state.setOutlivesNode);
  return (
    <Section label="New terminals on computers">
      <SwitchRow
        label="Go on when tsynapse restarts"
        hint="Needs tmux 3.3 or newer there"
        value={outlivesNode}
        onChange={setOutlivesNode}
      />
    </Section>
  );
}

function shortcutsHere() {
  const isMac = navigator.userAgent.includes('Mac OS');
  return [
    ['Copy the selection', isMac ? '⌘C' : 'Ctrl+Shift+C'],
    ['Paste', isMac ? '⌘V' : 'Ctrl+Shift+V'],
    ['Leave the terminal with the keyboard', 'Ctrl+Shift+L'],
    ...(canDivide
      ? [
          ['Divide to the right', isMac ? '⌘D' : 'Ctrl+Shift+D'],
          ['Divide downwards', isMac ? '⌘E' : 'Ctrl+Shift+E'],
          ['Go to the terminal beside it', isMac ? '⌥⌘ and an arrow' : 'Alt and an arrow'],
        ]
      : []),
  ] as const;
}

function Shortcuts() {
  return (
    <Section label="Keyboard">
      {shortcutsHere().map(([action, keys]) => (
        <XStack key={keys} justify="space-between" gap="$3">
          <Text shrink={1}>{action}</Text>
          <Text color="$textMuted">{keys}</Text>
        </XStack>
      ))}
    </Section>
  );
}

type EndSessionProps = {
  readonly nodeId: string;
  readonly tmux: NonNullable<Terminal['tmux']>;
  readonly computer: string;
};

function EndSession({ nodeId, tmux, computer }: EndSessionProps) {
  const ending = useEndTmux({ nodeId, id: tmux.sessionId });
  const shown = useStillShown();
  const session = useTmuxSessions(true).find(
    (known) => known.nodeId === nodeId && known.id === tmux.sessionId,
  );
  const name = sessionTitle(tmux);
  const end = async () => {
    if (!(await confirmEnd({ name, computer, session }))) return;
    await ending.mutateOnce()?.then(
      () => {
        if (shown.current) void SheetManager.hide(sheetId, { payload: undefined });
      },
      (error: unknown) => showFailure(`Could not end “${name}”`, error),
    );
  };
  return (
    <Button icon={Trash2} busy={ending.isPending} onPress={() => void end()}>
      End the session
    </Button>
  );
}

function CloseTerminal({ terminalId, computer }: OptionsRequest) {
  const closing = useCloseTerminal(terminalId);
  const shown = useStillShown();
  const { data: terminals } = useTerminals(true);
  const terminal = terminals?.find(({ id }) => id === terminalId);
  const { running, tmux } = terminal ?? {};
  const close = async () => {
    if (!tmux && !(await confirmClose({ computer, running }))) return;
    await closing.mutateOnce()?.then(
      () => {
        if (shown.current) void SheetManager.hide(sheetId, { payload: 'closed' });
      },
      (error: unknown) => showFailure('Could not close the terminal', error),
    );
  };
  if (terminal && tmux) {
    return (
      <Section label={`tmux · ${sessionTitle(tmux)}`}>
        <Button icon={LogOut} busy={closing.isPending} onPress={() => void close()}>
          Leave, the session goes on
        </Button>
        <EndSession nodeId={terminal.nodeId} tmux={tmux} computer={computer} />
      </Section>
    );
  }
  return (
    <Button icon={Trash2} busy={closing.isPending} onPress={() => void close()}>
      Close the terminal
    </Button>
  );
}

export function TerminalOptionsSheet({ payload }: SheetProps<'terminal-options-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="Terminal options" subtitle={payload?.computer}>
      <SheetScroll>
        <YStack gap="$5">
          <TextSize />
          {canDetectScreenReader ? null : <ScreenReader />}
          <NewTerminals />
          {usesTouch() ? null : <Shortcuts />}
          {payload ? <CloseTerminal {...payload} /> : null}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}
