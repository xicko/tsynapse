import { styled, YStack } from 'tamagui';

export const Card = styled(YStack, {
  bg: '$surface',
  borderWidth: '$line.hairline',
  borderColor: '$borderColor',
  rounded: '$5',
  p: '$4',
  gap: '$2',
});
