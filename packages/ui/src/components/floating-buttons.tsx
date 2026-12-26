import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { YGroup } from 'tamagui';

import { IconButton } from './icon-button';

type FloatingButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: () => void;
};

const edge = 24;

export function FloatingButtons({ children }: { readonly children: ReactNode }) {
  const { bottom } = useSafeAreaInsets();
  return (
    <YGroup position="absolute" r={edge} b={edge + bottom}>
      {children}
    </YGroup>
  );
}

export function FloatingButton(props: FloatingButtonProps) {
  return <IconButton look="primary" large {...props} />;
}
