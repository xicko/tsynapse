import type { X } from '@tamagui/lucide-icons';
import { scale } from '@tsynapse/ui';
import { Platform, StyleSheet } from 'react-native';
import { Text, View } from 'tamagui';

import { BarButton } from './bar-button';
import { Fading } from './fading';
import { LiveMark, type Live } from './live-mark';
import { NoticeMark, type Notice } from './notice-mark';

const largestScale = 2;

type TabItemProps = {
  readonly title: string;
  readonly icon: typeof X;
  readonly width: number;
  readonly active: boolean;
  readonly notice?: Notice | undefined;
  readonly live?: Live;
  readonly onPress: () => void;
  readonly onLongPress: () => void;
};

export function TabItem({
  title,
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
      role="tab"
      width={width}
      aria-label={[title, notice?.text, live].filter(Boolean).join(', ')}
      aria-selected={active}
      onPress={onPress}
      {...(Platform.OS === 'web' ? {} : { onLongPress })}
    >
      <View px="$3.5" py="$1">
        <Fading shown={active} style={StyleSheet.absoluteFill}>
          <View flex={1} rounded="$round" bg="$accentSurface" />
        </Fading>
        <View>
          <Icon
            size={scale.icon.large}
            strokeWidth={active ? scale.line.strong : scale.line.fine}
            color={color}
          />
          <LiveMark live={live} />
          <NoticeMark notice={notice} />
        </View>
      </View>
      <Text
        fontSize="$0.5"
        maxFontSizeMultiplier={largestScale}
        numberOfLines={1}
        maxW={width}
        text="center"
        fontWeight="600"
        color={color}
      >
        {title}
      </Text>
    </BarButton>
  );
}
