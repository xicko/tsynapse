import { shadow } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import type { LayoutChangeEvent } from 'react-native';
import { YStack } from 'tamagui';

type MessageBoxProps = {
  readonly isFocused: boolean;
  readonly onLayout: (event: LayoutChangeEvent) => void;
  readonly children: ReactNode;
};

export function MessageBox({ isFocused, onLayout, children }: MessageBoxProps) {
  return (
    <YStack
      bg="$raised"
      rounded="$6"
      boxShadow={shadow.raised}
      borderWidth="$line.hairline"
      borderColor={isFocused ? '$borderStrong' : '$borderButton'}
      onLayout={onLayout}
    >
      {children}
    </YStack>
  );
}
