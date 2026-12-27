import { faded, focusRing, reachable } from '@tsynapse/ui';
import { styled, YStack, type YStackProps } from 'tamagui';

const Frame = styled(YStack, {
  tag: 'button',
  minH: '$bar',
  items: 'center',
  justify: 'center',
  px: 0,
  pt: '$2',
  pb: '$1.5',
  gap: '$0.5',
  borderWidth: 0,
  bg: 'transparent',
  rounded: '$4',
  cursor: 'pointer',
  pressStyle: { opacity: faded.pressed },
  focusVisibleStyle: focusRing,
});

export function BarButton(props: YStackProps) {
  return <Frame {...reachable} {...props} />;
}
