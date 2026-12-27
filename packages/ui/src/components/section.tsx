import type { ReactNode } from 'react';
import { View } from 'tamagui';

import { Text } from './text';
import { WithInfo, type OnInfo } from './with-info';

type SectionProps = {
  readonly label: string;
  readonly onInfo?: OnInfo | undefined;
  readonly children: ReactNode;
};

export function Section({ label, onInfo, children }: SectionProps) {
  return (
    <View gap="$2">
      <WithInfo label={label} onInfo={onInfo}>
        <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
          {label}
        </Text>
      </WithInfo>
      {children}
    </View>
  );
}
