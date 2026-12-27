import { t } from '@lingui/core/macro';
import { BottomSheet, Group, oneOff, Row, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { isLoopback } from '@/hub/address';
import { useHub } from '@/hub/hub-session';

import { CodePicture } from './code-picture';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'add-device-sheet': SheetDefinition;
  }
}

const codeSize = oneOff(232, 'a camera reads it from an arm away');

function Code({ hubUrl }: { readonly hubUrl: string }) {
  return (
    <>
      <YStack items="center">
        <YStack
          rounded="$4"
          overflow="hidden"
          borderWidth="$line.hairline"
          borderColor="$borderColor"
        >
          <CodePicture
            text={`${hubUrl}/connect`}
            label={t`Code with the address of the hub`}
            size={codeSize}
          />
        </YStack>
      </YStack>
      <Text color="$textMuted">{t`Turn on Tailscale on the phone and scan this. The desktop app finds the hub by itself.`}</Text>
      <Group>
        <Row
          title={t`Copy the address`}
          detail={hubUrl}
          icon="copy"
          trailing={null}
          onPress={() => void copyText(hubUrl, t`Address`)}
        />
      </Group>
    </>
  );
}

export function AddDeviceSheet() {
  const { hubUrl } = useHub();
  return (
    <BottomSheet id="add-device-sheet" title={t`Connect another device`}>
      {isLoopback(hubUrl) ? (
        <Text color="$textMuted">
          {t`${hubUrl} works only on this computer. Use its Tailscale name as the address, then the code appears.`}
        </Text>
      ) : (
        <Code hubUrl={hubUrl} />
      )}
    </BottomSheet>
  );
}
