import type { ReactNode } from 'react';
import { BackHandler, Modal, Platform } from 'react-native';
import { FullWindowOverlay } from 'react-native-screens';

export function LockCover({ children }: { readonly children: ReactNode }) {
  if (Platform.OS === 'ios') return <FullWindowOverlay>{children}</FullWindowOverlay>;
  return (
    <Modal
      visible
      animationType="none"
      statusBarTranslucent
      navigationBarTranslucent
      onRequestClose={() => BackHandler.exitApp()}
    >
      {children}
    </Modal>
  );
}
