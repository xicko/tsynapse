import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { Copy } from '@tamagui/lucide-icons';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { SheetScroll } from '@/components/sheet-scroll';
import { isLoopback } from '@/hub/address';
import { useHub } from '@/hub/hub-session';

import { CodePicture } from './code-picture';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'add-device-sheet': SheetDefinition;
  }
}

const codeSize = 232;

function Code({ hubUrl }: { readonly hubUrl: string }) {
  return (
    <>
      <YStack items="center">
        <YStack rounded="$4" overflow="hidden" borderWidth={1} borderColor="$borderColor">
          <CodePicture
            text={`${hubUrl}/connect`}
            label="Code with the address of the hub"
            size={codeSize}
          />
        </YStack>
      </YStack>
      <Text color="$textMuted">
        On a phone, turn on Tailscale, point the camera at this code and open the link. The desktop
        app finds the hub by itself.
      </Text>
      <Group>
        <Row
          title="Copy the address"
          detail={hubUrl}
          icon={Copy}
          trailing={null}
          onPress={() => void copyText(hubUrl, 'Address')}
        />
      </Group>
    </>
  );
}

export function AddDeviceSheet() {
  const { hubUrl } = useHub();
  return (
    <BottomSheet id="add-device-sheet" title="Connect another device">
      <SheetScroll>
        {isLoopback(hubUrl) ? (
          <Text color="$textMuted">
            {`This app reaches the hub at ${hubUrl}, which only works on this computer. Use the Tailscale name of this computer as the address first, then the code appears here.`}
          </Text>
        ) : (
          <Code hubUrl={hubUrl} />
        )}
      </SheetScroll>
    </BottomSheet>
  );
}
