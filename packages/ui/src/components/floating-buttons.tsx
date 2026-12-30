import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { getTokenValue, YGroup } from 'tamagui';

import { Button } from './button';
import { IconButton } from './icon-button';

type FloatingButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly named?: boolean;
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

const floats = { height: '$8', px: '$4', rounded: '$round' } as const;

export function FloatingButton({ named = false, ...props }: FloatingButtonProps) {
  if (named) {
    const { label, icon, onPress } = props;
    return (
      <Button look="primary" {...floats} icon={icon} onPress={onPress}>
        {label}
      </Button>
    );
  }
  return <IconButton look="primary" large {...props} />;
}
