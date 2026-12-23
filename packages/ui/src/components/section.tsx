import type { ReactNode } from 'react';
import { Text, View } from 'tamagui';

type SectionProps = {
  readonly label: string;
  readonly children: ReactNode;
};

export function Section({ label, children }: SectionProps) {
  return (
    <View gap="$2">
      <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
        {label}
      </Text>
      {children}
    </View>
  );
}
