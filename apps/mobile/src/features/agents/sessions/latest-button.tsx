import { ArrowDown } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

type LatestButtonProps = {
  readonly children: string;
  readonly onPress: () => void;
};

export function LatestButton({ children, onPress }: LatestButtonProps) {
  return (
    <Button
      position="absolute"
      b="$3"
      self="center"
      rounded={22}
      look="primary"
      icon={ArrowDown}
      onPress={onPress}
    >
      {children}
    </Button>
  );
}
