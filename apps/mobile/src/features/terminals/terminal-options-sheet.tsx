import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { AArrowDown, AArrowUp, LogOut } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Group, IconButton, Section, SwitchRow, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { XStack, YStack } from 'tamagui';

import { DeleteButton } from '@/components/delete-button';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';
import { canDivide } from '@/navigation/split/can-divide';
import { openSheet } from '@/sheets/open-sheet';

import type { OpenTerminal } from './here/shells-here';
import { canDetectScreenReader } from './pane/use-screen-reader';
import { confirmClose } from './terminal-row';
import { largestText, smallestText, useTerminalStore } from './terminal-store';
import { useAllTerminals, useCloseTerminal } from './terminals-queries';
import { confirmEnd } from './tmux/confirm-end';
import { useEndTmux, useTmuxSessions } from './tmux/tmux-queries';
import { sessionTitle } from './tmux/tmux-text';
import { usesTouch } from './uses-touch';

const sheetId = 'terminal-options-sheet';

type OptionsRequest = { readonly terminal: OpenTerminal; readonly computer: string };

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
    <Section label={t`Text size`}>
      <XStack gap="$3" items="center">
        <IconButton
          look="secondary"
          icon={AArrowDown}
          label={t`Smaller text`}
          disabled={textSize <= smallestText}
          onPress={() => setTextSize(textSize - 1)}
        />
        <Text aria-live="polite" aria-label={t`Text size ${textSize}`} minW="$6" text="center">
          {textSize}
        </Text>
        <IconButton
          look="secondary"
          icon={AArrowUp}
          label={t`Larger text`}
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
    <Section label={t`Screen reader`}>
      <Group>
        <SwitchRow
          label={t`Read the output`}
          icon="screenReader"
          value={screenReader}
          onChange={setScreenReader}
        />
      </Group>
    </Section>
  );
}

function NewTerminals() {
  const outlivesNode = useTerminalStore((state) => state.outlivesNode);
  const setOutlivesNode = useTerminalStore((state) => state.setOutlivesNode);
  return (
    <Section label={t`New terminals on computers`}>
      <Group>
        <SwitchRow
          label={t`Continue after a restart`}
          icon="goOn"
          hint={t`Needs tmux 3.3 or newer there`}
          value={outlivesNode}
          onChange={setOutlivesNode}
        />
      </Group>
    </Section>
  );
}

function shortcutsHere() {
  const isMac = navigator.userAgent.includes('Mac OS');
  return [
    [t`Copy the selection`, isMac ? '⌘C' : 'Ctrl+Shift+C'],
    [t`Paste`, isMac ? '⌘V' : 'Ctrl+Shift+V'],
    [t`Leave the terminal with the keyboard`, 'Ctrl+Shift+L'],
    ...(canDivide
      ? [
          [t`Divide to the right`, isMac ? '⌘D' : 'Ctrl+Shift+D'],
          [t`Divide downwards`, isMac ? '⌘E' : 'Ctrl+Shift+E'],
          [t`Go to the terminal beside it`, isMac ? t`⌥⌘ and an arrow` : t`Alt and an arrow`],
        ]
      : []),
  ] as const;
}

function Shortcuts() {
  return (
    <Section label={t`Keyboard`}>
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
      (error: unknown) => showFailure(t`Could not end “${name}”`, error),
    );
  };
  return (
    <DeleteButton
      busy={ending.isPending}
      onPress={() => void end()}
    >{t`End the session`}</DeleteButton>
  );
}

function CloseTerminal({ terminal: asked, computer }: OptionsRequest) {
  const closing = useCloseTerminal(asked);
  const shown = useStillShown();
  const { data: terminals } = useAllTerminals(true);
  const terminal = terminals?.find(({ id }) => id === asked.id);
  const { running, tmux } = terminal ?? {};
  const close = async () => {
    if (!tmux && !(await confirmClose({ computer, running, here: asked.here }))) return;
    await closing.mutateOnce()?.then(
      () => {
        if (shown.current) void SheetManager.hide(sheetId, { payload: 'closed' });
      },
      (error: unknown) => showFailure(t`Could not close the terminal`, error),
    );
  };
  if (terminal && tmux) {
    return (
      <Section label={`tmux · ${sessionTitle(tmux)}`}>
        <Button
          look="outline"
          icon={LogOut}
          busy={closing.isPending}
          onPress={() => void close()}
        >{t`Leave, the session continues`}</Button>
        <EndSession nodeId={terminal.nodeId} tmux={tmux} computer={computer} />
      </Section>
    );
  }
  return (
    <DeleteButton
      busy={closing.isPending}
      onPress={() => void close()}
    >{t`Close the terminal`}</DeleteButton>
  );
}

export function TerminalOptionsSheet({ payload }: SheetProps<'terminal-options-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Terminal options`} subtitle={payload?.computer}>
      <YStack gap="$5">
        <TextSize />
        {canDetectScreenReader ? null : <ScreenReader />}
        <NewTerminals />
        {usesTouch() ? null : <Shortcuts />}
        {payload ? <CloseTerminal {...payload} /> : null}
      </YStack>
    </BottomSheet>
  );
}
