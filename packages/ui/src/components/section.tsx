import type { ReactNode } from 'react';
import { Text, View } from 'tamagui';

type SectionProps = {
  readonly label: string;
  readonly children: ReactNode;
};

export function Section({ label, children }: SectionProps) {
  return (
    <View gap="$2">
      <Text role="heading" fontSize="$3" color="$color9">
        {label}
      </Text>
      {children}
    </View>
  );
}
