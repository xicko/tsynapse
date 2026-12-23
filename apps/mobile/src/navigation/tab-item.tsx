import type { X } from '@tamagui/lucide-icons';
import { motion, settle } from '@tsynapse/ui';
import { Platform, StyleSheet } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { Text, View } from 'tamagui';

import { BarButton } from './bar-button';
import { NoticeMark, type Notice } from './notice-mark';

const curve = cubicBezier(...settle);
const largestScale = 2;

type TabItemProps = {
  readonly role: 'tab' | 'button';
  readonly title: string;
  readonly caption: string;
  readonly icon: typeof X;
  readonly width: number;
  readonly active: boolean;
  readonly notice?: Notice | undefined;
  readonly onPress: () => void;
  readonly onLongPress: () => void;
};

function ActiveMark({ active }: { readonly active: boolean }) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  return (
    <Animated.View
      style={[
        StyleSheet.absoluteFill,
        {
          opacity: active ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: duration,
          transitionTimingFunction: curve,
        },
      ]}
    >
      <View flex={1} rounded={14} bg="$accentSurface" />
    </Animated.View>
  );
}

export function TabItem({
  role,
  title,
  caption,
  icon: Icon,
  width,
  active,
  notice,
  onPress,
  onLongPress,
}: TabItemProps) {
  const color = active ? '$accentText' : '$textMuted';
  return (
    <BarButton
      role={role}
      width={width}
      aria-label={[title, notice?.text].filter(Boolean).join(', ')}
      {...(role === 'tab' ? { 'aria-selected': active } : {})}
      onPress={onPress}
      {...(Platform.OS === 'web' ? {} : { onLongPress })}
    >
      <View px={14} py={3}>
        <ActiveMark active={active} />
        <View>
          <Icon size={22} strokeWidth={active ? 2 : 1.5} color={color} />
          <NoticeMark notice={notice} />
        </View>
      </View>
      <Text
        fontSize={10}
        maxFontSizeMultiplier={largestScale}
        numberOfLines={1}
        maxW={width - 4}
        text="center"
        fontWeight="600"
        color={color}
      >
        {caption}
      </Text>
    </BarButton>
  );
}
