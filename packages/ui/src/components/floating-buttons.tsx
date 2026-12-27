import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { getTokenValue, YGroup } from 'tamagui';

import { IconButton } from './icon-button';

type FloatingButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: () => void;
};

export function FloatingButtons({ children }: { readonly children: ReactNode }) {
  const { bottom } = useSafeAreaInsets();
  const edge = Number(getTokenValue('$5', 'space'));
  return (
    <YGroup position="absolute" insetInlineEnd="$5" b={edge + bottom}>
      {children}
    </YGroup>
  );
}

export function FloatingButton(props: FloatingButtonProps) {
  return <IconButton look="primary" large {...props} />;
}
