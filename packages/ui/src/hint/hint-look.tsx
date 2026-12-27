import { styled, View } from 'tamagui';

import { Text } from '../components/text';
import { scale } from '../theme/scale';
import { shadow } from '../theme/shadows';

export const edgeOfHints = scale.space[2];
export const gapOfHints = scale.space[1.5];

export const HintFrame = styled(View, {
  'aria-hidden': true,
  maxW: '$width.short',
  px: '$2',
  py: '$1',
  rounded: '$3',
  borderWidth: '$line.hairline',
  borderColor: '$borderColor',
  bg: '$raised',
  boxShadow: shadow.hint,
  pointerEvents: 'none',
});

export function HintText({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$2" color="$color">
      {children}
    </Text>
  );
}
