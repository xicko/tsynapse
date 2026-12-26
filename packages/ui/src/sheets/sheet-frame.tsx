import type { ReactNode } from 'react';
import ActionSheet from 'react-native-actions-sheet';
import { useTheme, View, YStack } from 'tamagui';

import { DialogFrame, type DialogForm } from '../components/dialog-frame';
import { useShowsDialogs } from '../components/dialog-window';
import { SmoothHeight } from '../components/reveal';
import { motion } from '../theme/motion';
import { scale } from '../theme/scale';
import { ToastHost } from '../toast/toast';

const maxWidth = scale.width.wide;
const corner = scale.radius[7];
const calmly = { duration: motion.standard, dampingRatio: 1, overshootClamping: true } as const;
const wholeWindow = {
  width: '100%',
  height: '100%',
  maxWidth: '100%',
  backgroundColor: 'transparent',
} as const;

type SheetFrameProps = {
  readonly id: string;
  readonly inWideWindow: DialogForm;
  readonly header: ReactNode;
  readonly children: ReactNode;
  readonly onClose: () => void;
};

export function SheetFrame({ id, inWideWindow, header, children, onClose }: SheetFrameProps) {
  const theme = useTheme();
  const showsDialogs = useShowsDialogs();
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
          onClose={onClose}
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
      indicatorStyle={{
        backgroundColor: theme.borderStrong.val,
        width: scale.size[7],
        height: scale.size[1],
      }}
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
