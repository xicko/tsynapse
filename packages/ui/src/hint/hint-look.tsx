import { styled, Text, View } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';
import { shadow } from '../theme/shadows';

export const edgeOfHints = scale.space[2];
export const gapOfHints = scale.space[1.5];

const widest = oneOff(260, 'a hint of several words stays near its button');

export const HintFrame = styled(View, {
  'aria-hidden': true,
  maxW: widest,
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
