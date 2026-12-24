import type { X } from '@tamagui/lucide-icons';
import { Platform, StyleSheet } from 'react-native';
import { Text, View } from 'tamagui';

import { BarButton } from './bar-button';
import { Fading } from './fading';
import { LiveMark, type Live } from './live-mark';
import { NoticeMark, type Notice } from './notice-mark';

const largestScale = 2;

type TabItemProps = {
  readonly role: 'tab' | 'button';
  readonly title: string;
  readonly caption: string;
  readonly icon: typeof X;
  readonly width: number;
  readonly active: boolean;
  readonly notice?: Notice | undefined;
  readonly live?: Live;
  readonly onPress: () => void;
  readonly onLongPress: () => void;
};

export function TabItem({
  role,
  title,
  caption,
  icon: Icon,
  width,
  active,
  notice,
  live,
  onPress,
  onLongPress,
}: TabItemProps) {
  const color = active ? '$accentText' : '$textMuted';
  return (
    <BarButton
      role={role}
      width={width}
      aria-label={[title, notice?.text, live].filter(Boolean).join(', ')}
      {...(role === 'tab' ? { 'aria-selected': active } : {})}
      onPress={onPress}
      {...(Platform.OS === 'web' ? {} : { onLongPress })}
    >
      <View px={14} py={3}>
        <Fading shown={active} style={StyleSheet.absoluteFill}>
          <View flex={1} rounded={14} bg="$accentSurface" />
        </Fading>
        <View>
          <Icon size={22} strokeWidth={active ? 2 : 1.5} color={color} />
          <LiveMark live={live} />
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
