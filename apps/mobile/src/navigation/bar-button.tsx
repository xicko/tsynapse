import { Platform } from 'react-native';
import { styled, YStack, type YStackProps } from 'tamagui';

const Frame = styled(YStack, {
  tag: 'button',
  minH: 56,
  items: 'center',
  justify: 'center',
  px: 0,
  pt: '$2',
  pb: '$1.5',
  gap: 3,
  borderWidth: 0,
  bg: 'transparent',
  rounded: '$4',
  cursor: 'pointer',
  pressStyle: { opacity: 0.7 },
  focusVisibleStyle: {
    outlineColor: '$outlineColor',
    outlineStyle: 'solid',
    outlineWidth: 2,
    outlineOffset: -2,
  },
});

const reachable = Platform.OS === 'web' ? {} : { accessible: true };

export function BarButton(props: YStackProps) {
  return <Frame {...reachable} {...props} />;
}
