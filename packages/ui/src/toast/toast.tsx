import { CircleAlert, CircleCheck } from '@tamagui/lucide-icons';
import { Pressable } from 'react-native';
import Animated, { FadeInDown, FadeOutDown } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Text, View, XStack, YStack } from 'tamagui';

import { Button } from '../components/button';
import { motion } from '../theme/motion';
import { hideToast, useToastOnTop, type ShownToast } from './current-toast';
import { useKeyboardHeight } from './keyboard-height';

const looks = {
  info: { icon: CircleCheck, color: '$accentText' },
  error: { icon: CircleAlert, color: '$dangerText' },
} as const;

const aboveTabs = 96;
const aboveKeyboard = 12;
const arrives = FadeInDown.duration(motion.standard);
const leaves = FadeOutDown.duration(motion.quick);

function ToastCard({ title, message, tone = 'info', action }: ShownToast) {
  const { icon: Icon, color } = looks[tone];
  return (
    <XStack
      width="92%"
      maxW={440}
      items="center"
      gap="$3"
      px="$4"
      py="$3"
      bg="$raised"
      rounded="$5"
      borderWidth={1}
      borderColor="$borderColor"
      boxShadow="0 8px 24px rgba(0, 0, 0, 0.24)"
    >
      <Pressable
        role="alert"
        aria-live={tone === 'error' ? 'assertive' : 'polite'}
        focusable={false}
        onPress={hideToast}
        style={{ flex: 1, flexDirection: 'row', alignItems: 'center', gap: 12 }}
      >
        <View shrink={0}>
          <Icon size={20} color={color} />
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
          look="ghost"
          px="$3"
          my="$-2"
          onPress={() => {
            hideToast();
            action.onPress();
          }}
        >
          <Button.Text color="$accentText" fontWeight="600">
            {action.label}
          </Button.Text>
        </Button>
      ) : null}
    </XStack>
  );
}

export function ToastHost() {
  const toast = useToastOnTop();
  const insets = useSafeAreaInsets();
  const keyboard = useKeyboardHeight();
  const bottom = keyboard > 0 ? keyboard + aboveKeyboard : insets.bottom + aboveTabs;
  return (
    <View position="absolute" l={0} r={0} b={bottom} pointerEvents="box-none">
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
    </View>
  );
}
