import { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import ActionSheet, { SheetManager } from 'react-native-actions-sheet';
import { Text, useTheme, View, XStack, YStack } from 'tamagui';

import { motion } from '../theme/motion';
import { ToastHost } from '../toast/toast';
import { Button } from './button';
import { DialogFrame, type DialogForm } from './dialog-frame';
import { useShowsDialogs } from './dialog-window';
import { Reveal, SmoothHeight } from './reveal';

const maxWidth = 640;
const corner = 24;
const calmly = { duration: motion.standard, dampingRatio: 1, overshootClamping: true } as const;
const wholeWindow = {
  width: '100%',
  height: '100%',
  maxWidth: '100%',
  backgroundColor: 'transparent',
} as const;

type BottomSheetProps = {
  readonly id: string;
  readonly title: string;
  readonly subtitle?: string | undefined;
  readonly inWideWindow?: DialogForm;
  readonly children: ReactNode;
};

type SheetHeaderProps = Pick<BottomSheetProps, 'title' | 'subtitle'> & {
  readonly onClose: () => void;
};

function SheetHeader({ title, subtitle, onClose }: SheetHeaderProps) {
  return (
    <XStack justify="space-between" items="center">
      <YStack flex={1} justify="center">
        <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={1}>
          {title}
        </Text>
        <Reveal open={Boolean(subtitle)}>
          <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
            {subtitle}
          </Text>
        </Reveal>
      </YStack>
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        icon={<X size={20} />}
        aria-label="Close"
        onPress={onClose}
      />
    </XStack>
  );
}

export function BottomSheet({
  id,
  title,
  subtitle,
  inWideWindow = 'dialog',
  children,
}: BottomSheetProps) {
  const theme = useTheme();
  const showsDialogs = useShowsDialogs();
  const close = () => void SheetManager.hide(id);
  const header = <SheetHeader title={title} subtitle={subtitle} onClose={close} />;
  if (showsDialogs) {
    return (
      <ActionSheet
        id={id}
        animated={false}
        gestureEnabled={false}
        disableElevation
        overdrawEnabled={false}
        containerStyle={wholeWindow}
        testIDs={{ modal: `${id}-window`, sheet: id }}
        ExtraOverlayComponent={<ToastHost />}
      >
        <DialogFrame
          form={inWideWindow}
          backdropId={`${id}-backdrop`}
          header={header}
          onClose={close}
        >
          {children}
        </DialogFrame>
      </ActionSheet>
    );
  }
  return (
    <ActionSheet
      id={id}
      gestureEnabled
      overdrawEnabled={false}
      openAnimationConfig={calmly}
      indicatorStyle={{ backgroundColor: theme.borderStrong.val, width: 40, height: 4 }}
      containerStyle={{
        backgroundColor: theme.raised.val,
        borderTopLeftRadius: corner,
        borderTopRightRadius: corner,
        maxWidth,
      }}
      testIDs={{ modal: `${id}-window`, sheet: id, backdrop: `${id}-backdrop` }}
      ExtraOverlayComponent={<ToastHost />}
    >
      <View px="$4" pt="$2">
        {header}
      </View>
      <SmoothHeight>
        <YStack px="$4" pt="$4" pb="$5" gap="$4">
          {children}
        </YStack>
      </SmoothHeight>
    </ActionSheet>
  );
}
