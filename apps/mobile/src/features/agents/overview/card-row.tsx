import type { ReactElement } from 'react';
import { View, XStack } from 'tamagui';

type CardRowProps = {
  readonly columns: number;
  readonly children: readonly ReactElement[];
};

export function CardRow({ columns, children }: CardRowProps) {
  return (
    <XStack gap="$3">
      {Array.from({ length: columns }, (_, column) => (
        <View key={children[column]?.key ?? column} grow={1} shrink={1} flexBasis={0} minW={0}>
          {children[column]}
        </View>
      ))}
    </XStack>
  );
}
