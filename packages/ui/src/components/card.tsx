import { styled, YStack } from 'tamagui';

export const Card = styled(YStack, {
  bg: '$background',
  borderWidth: 1,
  borderColor: '$borderColor',
  rounded: '$4',
  p: '$4',
  gap: '$2',
});
