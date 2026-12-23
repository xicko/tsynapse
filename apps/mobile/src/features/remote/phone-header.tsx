import type { Device } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, Reveal, StatusDot, type BadgeTone } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { ObstacleLine } from './obstacle-line';
import { usePhoneConnection, type PhoneConnection } from './phone-connection';

const openDevices = () => void SheetManager.show('remote-device-sheet');

const tones: Readonly<Record<PhoneConnection['kind'], BadgeTone>> = {
  checking: 'neutral',
  connecting: 'neutral',
  ready: 'success',
  resting: 'neutral',
  missing: 'danger',
};

function shortText(connection: PhoneConnection): string {
  return connection.kind === 'missing' ? 'Not connected' : connection.text;
}

export function ChooseDevice() {
  return (
    <Button
      look="ghost"
      rounded={0}
      height={48}
      borderBottomWidth={1}
      borderBottomColor="$borderColor"
      iconAfter={ChevronDown}
      onPress={openDevices}
    >
      Select device
    </Button>
  );
}

export function PhoneHeader({ device }: { readonly device: Device }) {
  const connection = usePhoneConnection(device);
  const waits = connection.kind === 'connecting' || connection.kind === 'checking';
  const state = shortText(connection);
  return (
    <YStack borderBottomWidth={1} borderBottomColor="$borderColor">
      <Button
        look="ghost"
        rounded={0}
        height="auto"
        minH={48}
        py="$1.5"
        aria-label={`Device: ${device.displayName}, ${state}`}
        onPress={openDevices}
      >
        <XStack items="center" gap="$2.5" maxW="100%">
          <View width={20} items="center">
            {waits ? (
              <Spinner size="small" color="$color" />
            ) : (
              <StatusDot tone={tones[connection.kind]} />
            )}
          </View>
          <YStack shrink={1} minW={0}>
            <Text fontWeight="600" numberOfLines={1}>
              {device.displayName}
            </Text>
            <Text role="status" fontSize="$1" color="$textMuted" numberOfLines={1}>
              {state}
            </Text>
          </YStack>
          <View shrink={0}>
            <ChevronDown size={16} />
          </View>
        </XStack>
      </Button>
      <Reveal open={connection.kind === 'missing'}>
        {connection.kind === 'missing' ? (
          <View px="$3" pb="$2" width="100%" maxW={560} self="center">
            <ObstacleLine text={connection.text} wayOut={connection.wayOut} />
          </View>
        ) : null}
      </Reveal>
    </YStack>
  );
}
