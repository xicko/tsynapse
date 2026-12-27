import { BottomSheet, Button, IconButton, SheetButton, SheetButtons } from '@tsynapse/ui';
import { X } from '@tamagui/lucide-icons';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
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
        <Text flex={1} text="left" fontSize="$2" numberOfLines={3}>
          {text}
        </Text>
      </Button>
      <IconButton label={`Forget ${text}`} icon={X} onPress={() => forgetCommand(text)} />
    </XStack>
  );
}

export function CommandHistorySheet() {
  const commands = useRemoteStore((state) => state.commands);
  const forgetCommands = useRemoteStore((state) => state.forgetCommands);
  return (
    <BottomSheet id={sheetId} title="Recent commands">
      <Text fontSize="$2" color="$textMuted">
        Only on this device, without PINs, passwords and typed text.
      </Text>
      <SheetScroll>
        {commands.length > 0 ? (
          <YStack gap="$2">
            {commands.map(({ text }) => (
              <RecentCommandRow key={text} text={text} />
            ))}
          </YStack>
        ) : (
          <Text text="center" py="$4" color="$textMuted">
            No recent commands.
          </Text>
        )}
      </SheetScroll>
      <SheetButtons>
        <SheetButton
          disabled={commands.length === 0}
          onPress={() => {
            forgetCommands();
            answer();
          }}
        >
          Clear history
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
