import type { X } from '@tamagui/lucide-icons';
import { focusRing, motion, scale, Text } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { Platform } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { styled, View, XStack } from 'tamagui';

import { LiveMark, type Live } from './live-mark';
import { NoticeMark, type Notice } from './notice-mark';

const Frame = styled(XStack, {
  tag: 'button',
  items: 'center',
  shrink: 0,
  height: Platform.OS === 'web' ? '$true' : '$8',
  mx: '$2',
  px: '$3',
  gap: '$3.5',
  rounded: '$4',
  borderWidth: 0,
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
  variants: {
    current: { true: { bg: '$control', hoverStyle: { bg: '$control' } } },
  } as const,
});

const reachable = Platform.OS === 'web' ? {} : { accessible: true };

type SidebarRowProps = {
  readonly title: string;
  readonly icon: typeof X | ReactElement;
  readonly open: boolean;
  readonly role?: 'link' | 'button';
  readonly current?: boolean;
  readonly notice?: Notice | undefined;
  readonly live?: Live;
  readonly hint?: string | undefined;
  readonly onPress: () => void;
};

export function SidebarRow({
  title,
  icon,
  open,
  role = 'link',
  current = false,
  notice,
  live,
  hint,
  onPress,
}: SidebarRowProps) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  const Icon = typeof icon === 'function' ? icon : undefined;
  const name = [title, notice?.text, live].filter(Boolean).join(', ');
  const tooltip = hint ? `${name} (${hint})` : name;
  return (
    <Frame
      {...reachable}
      {...(current ? { 'aria-current': 'page' as const } : {})}
      {...(open || Platform.OS !== 'web' ? {} : { title: tooltip })}
      role={role}
      aria-label={name}
      current={current}
      onPress={onPress}
    >
      <View width="$5" items="center" shrink={0}>
        {Icon ? (
          <Icon
            size={scale.icon.large}
            strokeWidth={current ? scale.line.strong : scale.line.fine}
            color={current ? '$accentText' : '$textMuted'}
          />
        ) : (
          (icon as ReactElement)
        )}
        <LiveMark live={live} />
        <NoticeMark notice={notice} />
      </View>
      <Animated.View
        style={{
          flex: 1,
          minWidth: 0,
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'space-between',
          opacity: open ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: duration,
        }}
      >
        <Text
          text="left"
          numberOfLines={1}
          fontSize="$3"
          fontWeight={current ? '600' : '500'}
          color={current ? '$accentText' : '$color'}
        >
          {title}
        </Text>
        {hint ? (
          <Text aria-hidden fontSize="$2" color="$textMuted">
            {hint}
          </Text>
        ) : null}
      </Animated.View>
    </Frame>
  );
}
