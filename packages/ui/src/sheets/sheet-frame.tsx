import ActionSheet from 'react-native-actions-sheet';
import { useTheme, View, YStack } from 'tamagui';

import { SmoothHeight } from '../components/reveal';
import { HintHostInside } from '../hint/hint-host';
import { motion } from '../theme/motion';
import { scale } from '../theme/scale';
import { ToastHost } from '../toast/toast';
import type { SheetFrameProps } from './sheet-frame-props';

const maxWidth = scale.width.wide;
const corner = scale.radius[7];
const calmly = { duration: motion.standard, dampingRatio: 1, overshootClamping: true } as const;

const overTheSheet = (
  <>
    <ToastHost />
    <HintHostInside />
  </>
);

export function SheetFrame({ id, header, children }: SheetFrameProps) {
  const theme = useTheme();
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
      ExtraOverlayComponent={overTheSheet}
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
