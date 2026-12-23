import { AArrowDown, AArrowUp, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Section } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Button, Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { SwitchRow } from '@/features/settings/switch-row';
import { showFailure } from '@/hub/show-failure';

import { canDetectScreenReader } from './pane/use-screen-reader';
import { confirmClose } from './terminal-row';
import { largestText, smallestText, useTerminalStore } from './terminal-store';
import { useCloseTerminal } from './terminals-queries';
import { usesTouch } from './uses-touch';

const sheetId = 'terminal-options-sheet';

type OptionsRequest = { readonly terminalId: string; readonly computer: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'terminal-options-sheet': SheetDefinition<{
      payload: OptionsRequest;
      returnValue: 'closed' | undefined;
    }>;
  }
}

export function showOptions(request: OptionsRequest): Promise<'closed' | undefined> {
  return SheetManager.show(sheetId, { payload: request });
}

function TextSize() {
  const { textSize, setTextSize } = useTerminalStore();
  return (
    <Section label="Text size">
      <XStack gap="$3" items="center">
        <Button
          width={52}
          height={44}
          p={0}
          icon={AArrowDown}
          aria-label="Smaller text"
          disabled={textSize <= smallestText}
          onPress={() => setTextSize(textSize - 1)}
        />
        <Text role="status" aria-label={`Text size ${textSize}`} minW={32} text="center">
          {textSize}
        </Text>
        <Button
          width={52}
          height={44}
          p={0}
          icon={AArrowUp}
          aria-label="Larger text"
          disabled={textSize >= largestText}
          onPress={() => setTextSize(textSize + 1)}
        />
      </XStack>
    </Section>
  );
}

function ScreenReader() {
  const { screenReader, setScreenReader } = useTerminalStore();
  return (
    <Section label="Read the output to a screen reader">
      <SwitchRow
        label="Read the output to a screen reader"
        value={screenReader}
        saving={false}
        onChange={setScreenReader}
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
  ] as const;
}

function Shortcuts() {
  return (
    <Section label="Keyboard">
      {shortcutsHere().map(([action, keys]) => (
        <XStack key={keys} justify="space-between" gap="$3">
          <Text shrink={1}>{action}</Text>
          <Text color="$color10">{keys}</Text>
        </XStack>
      ))}
    </Section>
  );
}

function CloseTerminal({ terminalId, computer }: OptionsRequest) {
  const closing = useCloseTerminal(terminalId);
  const close = async () => {
    if (!(await confirmClose(computer))) return;
    closing.mutate(undefined, {
      onSuccess: () => void SheetManager.hide(sheetId, { payload: 'closed' }),
      onError: (error) => showFailure('Could not close the terminal', error),
    });
  };
  return (
    <Button icon={Trash2} aria-busy={closing.isPending} onPress={() => void close()}>
      {closing.isPending ? 'Closing…' : 'Close the terminal'}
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
          {usesTouch() ? null : <Shortcuts />}
          {payload ? <CloseTerminal {...payload} /> : null}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}
