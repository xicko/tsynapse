import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Button, YGroup } from 'tamagui';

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

export function FloatingButton({ label, icon: Icon, onPress }: FloatingButtonProps) {
  return (
    <Button
      themeInverse
      width={48}
      height={48}
      p={0}
      aria-label={label}
      icon={<Icon size={20} />}
      onPress={onPress}
    />
  );
}
