import { scale } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { ScrollView } from 'react-native';
import { XStack } from 'tamagui';

type KeyRowProps = {
  readonly label: string;
  readonly children: ReactNode;
  readonly before?: ReactNode;
  readonly after?: ReactNode;
};

const content = { flexGrow: 1, gap: scale.space[1] };

export function KeyRow({ label, children, before, after }: KeyRowProps) {
  return (
    <XStack role="group" aria-label={label} gap="$1">
      {before}
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        keyboardShouldPersistTaps="always"
        style={{ flex: 1 }}
        contentContainerStyle={content}
      >
        {children}
      </ScrollView>
      {after}
    </XStack>
  );
}
