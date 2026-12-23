import { X } from '@tamagui/lucide-icons';
import { Modal } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Text, Theme, View, XStack } from 'tamagui';

import { reachable } from '@/components/reachable';

import { ZoomPicture } from './zoom-picture';

type PictureViewerProps = {
  readonly address: string;
  readonly name: string;
  readonly onClose: () => void;
};

export function PictureViewer({ address, name, onClose }: PictureViewerProps) {
  const { top } = useSafeAreaInsets();
  return (
    <Modal
      visible
      transparent
      animationType="fade"
      statusBarTranslucent
      navigationBarTranslucent
      onRequestClose={onClose}
    >
      <Theme name="dark">
        <View flex={1} bg="black" aria-label={name}>
          <ZoomPicture address={address} label={name} onFailed={onClose} onLeave={onClose} />
          <XStack position="absolute" t={top} l={0} r={0} p="$2" gap="$2" items="center">
            <View
              role="button"
              {...reachable}
              aria-label="Close"
              width={44}
              height={44}
              rounded={22}
              items="center"
              justify="center"
              bg="$surface"
              pressStyle={{ opacity: 0.7 }}
              onPress={onClose}
            >
              <X size={20} color="$color" />
            </View>
            <Text
              color="$color"
              bg="$surface"
              rounded="$4"
              px="$3"
              py="$2"
              shrink={1}
              numberOfLines={1}
            >
              {name}
            </Text>
          </XStack>
        </View>
      </Theme>
    </Modal>
  );
}
