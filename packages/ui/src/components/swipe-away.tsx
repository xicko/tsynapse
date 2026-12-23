import { Trash2 } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import Swipeable from 'react-native-gesture-handler/ReanimatedSwipeable';
import { Text, XStack } from 'tamagui';

const farEnough = 96;

type SwipeAwayProps = {
  readonly label: string;
  readonly onAway: () => void;
  readonly children: ReactNode;
};

function Behind({ label }: { readonly label: string }) {
  return (
    <XStack
      theme="danger"
      flex={1}
      items="center"
      justify="flex-end"
      gap="$2"
      px="$4"
      bg="$background"
      aria-hidden
    >
      <Trash2 size={20} color="$color" />
      <Text fontWeight="600" color="$color">
        {label}
      </Text>
    </XStack>
  );
}

export function SwipeAway({ label, onAway, children }: SwipeAwayProps) {
  if (Platform.OS === 'web') return children;
  return (
    <Swipeable
      friction={1.2}
      rightThreshold={farEnough}
      overshootRight
      renderRightActions={() => <Behind label={label} />}
      onSwipeableWillOpen={onAway}
    >
      {children}
    </Swipeable>
  );
}
