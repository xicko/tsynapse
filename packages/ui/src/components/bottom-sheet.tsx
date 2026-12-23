import { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import ActionSheet, { SheetManager } from 'react-native-actions-sheet';
import { Text, useTheme, XStack, YStack } from 'tamagui';

import { SheetToastHost } from '../toast/toast';
import { Button } from './button';

const maxWidth = 640;
const corner = 24;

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
      indicatorStyle={{ backgroundColor: theme.borderStrong.val, width: 40, height: 4 }}
      containerStyle={{
        backgroundColor: theme.raised.val,
        borderTopLeftRadius: corner,
        borderTopRightRadius: corner,
        maxWidth,
      }}
      testIDs={{ modal: `${id}-window`, sheet: id, backdrop: `${id}-backdrop` }}
      ExtraOverlayComponent={<SheetToastHost />}
    >
      <YStack px="$4" pt="$2" pb="$5" gap="$4">
        <XStack justify="space-between" items="center">
          <YStack flex={1} justify="center">
            <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={1}>
              {title}
            </Text>
            {subtitle ? (
              <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
                {subtitle}
              </Text>
            ) : null}
          </YStack>
          <Button
            look="ghost"
            width={44}
            height={44}
            p={0}
            icon={<X size={20} />}
            aria-label="Close"
            onPress={() => void SheetManager.hide(id)}
          />
        </XStack>
        {children}
      </YStack>
    </ActionSheet>
  );
}
