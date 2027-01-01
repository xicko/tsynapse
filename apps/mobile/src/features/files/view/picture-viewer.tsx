import { t } from '@lingui/core/macro';
import { X } from '@tamagui/lucide-icons';
import { IconButton, Name, ToastHost, useCoversPage } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Modal } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Theme, View, XStack } from 'tamagui';

import { ZoomPicture } from './zoom-picture';

type PictureViewerProps = {
  readonly address: string;
  readonly name: string;
  readonly isShortLived?: boolean;
  readonly onClose: () => void;
  readonly onShown?: () => void;
  readonly children?: ReactNode;
};

export function PictureViewer(props: PictureViewerProps) {
  const { address, name, isShortLived = false, onClose, onShown, children } = props;
  const { top } = useSafeAreaInsets();
  useCoversPage();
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
        <View flex={1} bg="$black" aria-label={name}>
          <ZoomPicture
            address={address}
            label={name}
            isShortLived={isShortLived}
            onFailed={onClose}
            onShown={onShown}
            onLeave={onClose}
          />
          <XStack position="absolute" t={top} l={0} r={0} p="$2" gap="$2" items="center">
            <IconButton look="secondary" label={t`Close`} icon={X} onPress={onClose} />
            <View shrink={1} minW={0} bg="$surface" rounded="$4" px="$3" py="$2">
              <Name color="$color" lines={1}>
                {name}
              </Name>
            </View>
            {children ? (
              <>
                <View flex={1} />
                {children}
              </>
            ) : null}
          </XStack>
          {children ? <ToastHost /> : null}
        </View>
      </Theme>
    </Modal>
  );
}
