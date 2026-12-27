import { CircleAlert, CircleCheck, Info, TriangleAlert } from '@tamagui/lucide-icons';
import { useEffect, useLayoutEffect, type ComponentProps } from 'react';
import { Pressable } from 'react-native';
import Animated, { FadeInDown, FadeInUp, FadeOutDown, FadeOutUp } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack, YStack } from 'tamagui';

import { useLiveRegion } from '../components/live-region';
import { Text } from '../components/text';
import { growthOfLetters } from '../theme/letters';
import { scale } from '../theme/scale';
import { Button } from '../components/button';
import { motion } from '../theme/motion';
import { shadow } from '../theme/shadows';
import { useAboveKeyboard } from './above-keyboard';
import {
  countToastDown,
  hideToast,
  keepToastAtTop,
  pressToast,
  useToastOnTop,
  type ShownToast,
} from './current-toast';
import { useLeastTime } from './least-time';
import { whileUsed } from './while-used';

const looks = {
  done: { icon: CircleCheck, color: '$successText', live: 'polite' },
  info: { icon: Info, color: '$accentText', live: 'polite' },
  warning: { icon: TriangleAlert, color: '$warningText', live: 'assertive' },
  error: { icon: CircleAlert, color: '$dangerText', live: 'assertive' },
} as const;

const aboveTabs = scale.space[11];
const belowStatusBar = scale.space[2];
const mostGrowth = 2;
const roomForWords = () => scale.size[12] * Math.min(growthOfLetters(), mostGrowth);
const moves = {
  bottom: {
    entering: FadeInDown.duration(motion.standard),
    exiting: FadeOutDown.duration(motion.quick),
  },
  top: {
    entering: FadeInUp.duration(motion.standard),
    exiting: FadeOutUp.duration(motion.quick),
  },
} as const;

function ToastCard({ title, message, tone = 'done', action }: ShownToast) {
  const { icon: Icon, color, live } = looks[tone];
  useEffect(() => countToastDown, []);
  return (
    <XStack
      width="92%"
      maxW="$width.narrow"
      flexWrap="wrap"
      items="center"
      justify="flex-end"
      gap="$3"
      px="$4"
      py="$3"
      bg="$raised"
      rounded="$5"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      boxShadow={shadow.menu}
      {...whileUsed}
    >
      <Pressable
        role="alert"
        aria-live={live}
        {...useLiveRegion(live)}
        focusable={false}
        onPress={hideToast}
        style={{
          flexGrow: 1,
          flexShrink: 1,
          flexBasis: 0,
          minWidth: roomForWords(),
          flexDirection: 'row',
          alignItems: 'center',
          gap: scale.space[3],
        }}
      >
        <View shrink={0}>
          <Icon size={scale.icon.large} color={color} />
        </View>
        <YStack flex={1} minW={0} gap="$0.5">
          <Text fontWeight="600" fontSize="$3">
            {title}
          </Text>
          {message ? (
            <Text fontSize="$2" color="$textMuted">
              {message}
            </Text>
          ) : null}
        </YStack>
      </Pressable>
      {action ? (
        <Button look="outline" px="$3" color="$accentText" fontWeight="600" onPress={pressToast}>
          {action.label}
        </Button>
      ) : null}
    </XStack>
  );
}

type PlaceProps = {
  readonly edge: 'top' | 'bottom';
  readonly toast: ShownToast | undefined;
  readonly style: ComponentProps<typeof Animated.View>['style'];
};

function Place({ edge, toast, style }: PlaceProps) {
  const { entering, exiting } = moves[edge];
  return (
    <Animated.View
      testID={`toast-place-${edge}`}
      pointerEvents="box-none"
      style={[{ position: 'absolute', left: 0, right: 0 }, style]}
    >
      {toast ? (
        <Animated.View
          key={toast.id}
          {...(toast.moved ? {} : { entering })}
          exiting={exiting}
          pointerEvents="box-none"
          style={{ alignItems: 'center' }}
        >
          <ToastCard {...toast} />
        </Animated.View>
      ) : null}
    </Animated.View>
  );
}

export function ToastHost({ coversButtons = false }: { readonly coversButtons?: boolean }) {
  const toast = useToastOnTop();
  useLeastTime();
  const insets = useSafeAreaInsets();
  const bottom = insets.bottom + aboveTabs;
  const aboveKeyboard = useAboveKeyboard(bottom);
  const atTop = coversButtons || toast?.atTop === true;
  useLayoutEffect(() => {
    if (toast && atTop) keepToastAtTop();
  }, [toast, atTop]);
  return (
    <>
      <Place edge="bottom" toast={atTop ? undefined : toast} style={[{ bottom }, aboveKeyboard]} />
      <Place
        edge="top"
        toast={atTop ? toast : undefined}
        style={{ top: insets.top + belowStatusBar }}
      />
    </>
  );
}
