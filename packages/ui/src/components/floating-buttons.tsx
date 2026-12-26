import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { YGroup } from 'tamagui';

import { IconButton } from './icon-button';

type FloatingButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: () => void;
};

export function FloatingButtons({ children }: { readonly children: ReactNode }) {
  return (
    <YGroup position="absolute" r={24} b={24}>
      {children}
    </YGroup>
  );
}

export function FloatingButton(props: FloatingButtonProps) {
  return <IconButton look="primary" large {...props} />;
}
