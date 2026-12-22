import { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import ActionSheet, { SheetManager } from 'react-native-actions-sheet';
import { Button, H6, Text, useTheme, XStack, YStack } from 'tamagui';

import { SheetToastHost } from '../toast/toast';

const maxWidth = 640;

type BottomSheetProps = {
  readonly id: string;
  readonly title: string;
  readonly subtitle?: string | undefined;
  readonly children: ReactNode;
};

export function BottomSheet({ id, title, subtitle, children }: BottomSheetProps) {
  const theme = useTheme();
  return (
    <ActionSheet
      id={id}
      gestureEnabled
      containerStyle={{ backgroundColor: theme.background.val, maxWidth }}
      testIDs={{ modal: `${id}-window`, sheet: id, backdrop: `${id}-backdrop` }}
      ExtraOverlayComponent={<SheetToastHost />}
    >
      <YStack p="$5" gap="$4">
        <XStack justify="space-between" items="center">
          <YStack flex={1} justify="center">
            <H6 numberOfLines={1}>{title}</H6>
            {subtitle ? (
              <Text fontSize="$2" color="$color9" numberOfLines={1}>
                {subtitle}
              </Text>
            ) : null}
          </YStack>
          <Button
            chromeless
            aspectRatio={1}
            p={0}
            icon={X}
            aria-label="Close"
            onPress={() => void SheetManager.hide(id)}
          />
        </XStack>
        {children}
      </YStack>
    </ActionSheet>
  );
}
