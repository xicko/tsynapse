import { BottomSheet, Button, Group, Name } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';
import { Text, XStack, YStack } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

import { SheetScroll } from '@/components/sheet-scroll';
import { openSheet } from '@/sheets/open-sheet';

import { useTrustedApps } from './trusted-apps';

const sheetId = 'trusted-apps-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'trusted-apps-sheet': SheetDefinition;
  }
}

export function openTrustedApps() {
  void openSheet(sheetId);
}

function Apps({ clipboard }: { readonly clipboard: PhoneClipboard }) {
  const { apps, forget } = useTrustedApps(clipboard);
  return (
    <SheetScroll>
      <Text color="$textMuted">
        {apps.length > 0
          ? 'A text that you mark in these apps goes to your other devices without a question.'
          : 'Every app is asked about again when it wants to send a text.'}
      </Text>
      {apps.length > 0 ? (
        <Group>
          {apps.map(({ packageName, name }) => (
            <XStack
              key={packageName}
              items="center"
              gap="$3"
              px="$4"
              py="$2.5"
              borderTopWidth={1}
              borderColor="$borderColor"
            >
              <YStack flex={1} minW={0} gap="$1">
                <Name fontSize="$3" lines={2}>
                  {name}
                </Name>
                <Text fontSize="$2" color="$textMuted">
                  {packageName}
                </Text>
              </YStack>
              <Button
                look="outline"
                aria-label={`Ask again for ${name}`}
                onPress={() => forget(packageName)}
              >
                Ask again
              </Button>
            </XStack>
          ))}
        </Group>
      ) : null}
    </SheetScroll>
  );
}

export function TrustedAppsSheet() {
  const { clipboard } = tsynapseNative;
  return (
    <BottomSheet id={sheetId} title="Apps that send without asking">
      {clipboard ? <Apps clipboard={clipboard} /> : null}
    </BottomSheet>
  );
}
