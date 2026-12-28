import { t } from '@lingui/core/macro';
import {
  BottomSheet,
  Button,
  codeStyle,
  IconButton,
  SheetButton,
  SheetButtons,
  showToast,
  Text,
} from '@tsynapse/ui';
import { X } from '@tamagui/lucide-icons';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';
import { XStack, YStack } from 'tamagui';

import { openSheet } from '@/sheets/open-sheet';

import { useRemoteStore } from './remote-store';

const sheetId = 'command-history-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'command-history-sheet': SheetDefinition<{ returnValue: string | undefined }>;
  }
}

export function pickRecentCommand(): Promise<string | undefined> {
  return openSheet(sheetId);
}

const answer = (text?: string) => void SheetManager.hide(sheetId, { payload: text });

const offerUndo = (title: string, bringBack: () => void) =>
  showToast({ title, action: { label: t`Undo`, onPress: bringBack } });

function RecentCommandRow({ text }: { readonly text: string }) {
  const forgetCommand = useRemoteStore((state) => state.forgetCommand);
  return (
    <XStack gap="$2">
      <Button
        flex={1}
        minW={0}
        height="auto"
        minH="$true"
        py="$2"
        justify="flex-start"
        aria-label={text}
        onPress={() => answer(text)}
      >
        <Text flex={1} text="left" fontSize="$2" numberOfLines={3} style={codeStyle}>
          {text}
        </Text>
      </Button>
      <IconButton
        label={t`Forget ${text}`}
        icon={X}
        onPress={() => offerUndo(t`Command forgotten`, forgetCommand(text))}
      />
    </XStack>
  );
}

export function CommandHistorySheet() {
  const commands = useRemoteStore((state) => state.commands);
  const forgetCommands = useRemoteStore((state) => state.forgetCommands);
  return (
    <BottomSheet id={sheetId} title={t`Recent commands`}>
      <Text fontSize="$2" color="$textMuted">
        {t`Only on this device, without PINs, passwords and typed text.`}
      </Text>
      {commands.length > 0 ? (
        <YStack gap="$2">
          {commands.map(({ text }) => (
            <RecentCommandRow key={text} text={text} />
          ))}
        </YStack>
      ) : (
        <Text text="center" py="$4" color="$textMuted">
          {t`No recent commands.`}
        </Text>
      )}
      <SheetButtons>
        <SheetButton
          icon="clear"
          disabled={commands.length === 0}
          onPress={() => {
            offerUndo(t`History cleared`, forgetCommands());
            answer();
          }}
        >
          {t`Clear history`}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
