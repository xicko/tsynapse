import { t } from '@lingui/core/macro';
import { BottomSheet, Button, Group, Name, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { XStack, YStack } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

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
    <>
      {apps.length > 0 ? (
        <Group>
          {apps.map(({ packageName, name }) => (
            <XStack
              key={packageName}
              items="center"
              gap="$3"
              px="$4"
              py="$2.5"
              borderTopWidth="$line.hairline"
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
                aria-label={t`Ask again for ${name}`}
                onPress={() => forget(packageName)}
              >{t`Ask again`}</Button>
            </XStack>
          ))}
        </Group>
      ) : (
        <Text color="$textMuted">{t`Every app asks again.`}</Text>
      )}
    </>
  );
}

export function TrustedAppsSheet() {
  const { clipboard } = tsynapseNative;
  return (
    <BottomSheet id={sheetId} title={t`Apps that send without asking`}>
      {clipboard ? <Apps clipboard={clipboard} /> : null}
    </BottomSheet>
  );
}
