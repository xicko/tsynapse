import type { Device } from '@tsynapse/api';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';
import { YStack } from 'tamagui';

import { SendTextCard } from './send-text-card';
import { UnlockCard } from './unlock-card';

export function ToolsTab({ device }: { readonly device: Device }) {
  return (
    <KeyboardAwareScrollView keyboardShouldPersistTaps="handled" bottomOffset={80}>
      <YStack width="100%" maxW={560} self="center" p="$3" gap="$4">
        <UnlockCard key={`unlock-${device.id}`} device={device} />
        <SendTextCard key={`text-${device.id}`} device={device} />
      </YStack>
    </KeyboardAwareScrollView>
  );
}
