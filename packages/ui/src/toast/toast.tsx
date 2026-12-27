import { CircleAlert, CircleCheck, Info, TriangleAlert } from '@tamagui/lucide-icons';
import { Pressable } from 'react-native';
import Animated, { FadeInDown, FadeOutDown } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Text, View, XStack, YStack } from 'tamagui';

import { scale } from '../theme/scale';
import { Button } from '../components/button';
import { motion } from '../theme/motion';
import { shadow } from '../theme/shadows';
import { useAboveKeyboard } from './above-keyboard';
import { hideToast, useToastOnTop, type ShownToast } from './current-toast';

const looks = {
  done: { icon: CircleCheck, color: '$successText', live: 'polite' },
  info: { icon: Info, color: '$accentText', live: 'polite' },
  warning: { icon: TriangleAlert, color: '$warningText', live: 'assertive' },
  error: { icon: CircleAlert, color: '$dangerText', live: 'assertive' },
} as const;

const aboveTabs = 96;
const arrives = FadeInDown.duration(motion.standard);
const leaves = FadeOutDown.duration(motion.quick);

function ToastCard({ title, message, tone = 'done', action }: ShownToast) {
  const { icon: Icon, color, live } = looks[tone];
  return (
    <XStack
      width="92%"
      maxW="$width.narrow"
      items="center"
      gap="$3"
      px="$4"
      py="$3"
      bg="$raised"
      rounded="$5"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      boxShadow={shadow.menu}
    >
      <Pressable
        role="alert"
        aria-live={live}
        focusable={false}
        onPress={hideToast}
        style={{ flex: 1, flexDirection: 'row', alignItems: 'center', gap: scale.space[3] }}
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
        <Button
          look="outline"
          px="$3"
          color="$accentText"
          fontWeight="600"
          onPress={() => {
            hideToast();
            action.onPress();
          }}
        >
          {action.label}
        </Button>
      ) : null}
    </XStack>
  );
}

export function ToastHost() {
  const toast = useToastOnTop();
  const bottom = useSafeAreaInsets().bottom + aboveTabs;
  const aboveKeyboard = useAboveKeyboard(bottom);
  return (
    <Animated.View
      testID="toast-place"
      pointerEvents="box-none"
      style={[{ position: 'absolute', left: 0, right: 0, bottom }, aboveKeyboard]}
    >
      {toast ? (
        <Animated.View
          key={toast.id}
          {...(toast.moved ? {} : { entering: arrives })}
          exiting={leaves}
          pointerEvents="box-none"
          style={{ alignItems: 'center' }}
        >
          <ToastCard {...toast} />
        </Animated.View>
      ) : null}
    </Animated.View>
  );
}
