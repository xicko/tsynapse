import { WifiOff } from '@tamagui/lucide-icons';
import { Reveal } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, XStack } from 'tamagui';

import { useWaitingChanges } from '@/changes/use-pending-changes';

import { useHubMissing } from './connection-watch';
import { useReach } from './use-reach';

const reachable = Platform.OS === 'web' ? {} : { accessible: true };

const noHub = 'No connection to the hub. Trying again…';

const textFor = {
  ok: noHub,
  'no-hub': noHub,
  'no-tailnet': 'Tailscale is off on this device.',
  'no-network': 'This device is offline.',
} as const;

function waitingText(count: number): string {
  return count === 1 ? '1 change waits.' : `${count} changes wait.`;
}

export function ConnectionLine() {
  const missing = useHubMissing();
  const reach = textFor[useReach()];
  const waiting = useWaitingChanges();
  const text = waiting > 0 ? `${reach} ${waitingText(waiting)}` : reach;
  return (
    <Reveal open={missing}>
      <XStack
        {...reachable}
        tag="button"
        role="button"
        aria-label={`${text} Show what to do`}
        aria-live="polite"
        items="center"
        justify="center"
        gap="$2"
        minH={44}
        width="100%"
        mb="$2"
        px="$4"
        borderWidth={0}
        bg="$warningSurface"
        cursor="pointer"
        pressStyle={{ bg: '$warningBorder' }}
        focusVisibleStyle={{
          outlineColor: '$outlineColor',
          outlineStyle: 'solid',
          outlineWidth: 2,
          outlineOffset: -2,
        }}
        onPress={() => void SheetManager.show('connection-sheet')}
      >
        <WifiOff size={16} color="$warningText" />
        <Text shrink={1} fontSize="$2" fontWeight="600" color="$warningText">
          {text}
        </Text>
      </XStack>
    </Reveal>
  );
}
