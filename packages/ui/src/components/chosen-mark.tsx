import { Check } from '@tamagui/lucide-icons';
import { View } from 'tamagui';

export function ChosenMark({ size }: { readonly size: number }) {
  return (
    <View
      theme="accent"
      aria-hidden
      width={size}
      height={size}
      shrink={0}
      rounded={size / 2}
      bg="$background"
      items="center"
      justify="center"
    >
      <Check size="$icon.large" color="$color" />
    </View>
  );
}
