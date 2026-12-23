import { WifiOff } from '@tamagui/lucide-icons';
import { Reveal } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, XStack } from 'tamagui';

import { useOffline } from '@/hub/use-offline';

import { useHubMissing } from './connection-watch';

const reachable = Platform.OS === 'web' ? {} : { accessible: true };

export function ConnectionLine() {
  const missing = useHubMissing();
  const offline = useOffline();
  const text = offline ? 'This device is offline' : 'No connection to the hub. Trying again…';
  return (
    <Reveal open={missing}>
      <XStack
        {...reachable}
        tag="button"
        role="button"
        aria-label={`${text}. Show what to do`}
        aria-live="polite"
        items="center"
        justify="center"
        gap="$2"
        minH={44}
        width="100%"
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
