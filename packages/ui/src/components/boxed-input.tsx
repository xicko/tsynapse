import { useState, type ComponentProps, type ReactNode } from 'react';
import { Input, styled, XStack } from 'tamagui';

import { focusRing } from '../theme/focus-ring';
import { scale } from '../theme/scale';
import { typedLook } from '../theme/typed-look';

const Box = styled(XStack, {
  minW: 0,
  minH: '$true',
  items: 'center',
  borderWidth: '$line.hairline',
  borderColor: '$borderStrong',
  rounded: '$4',
  bg: '$field',
  variants: {
    focused: { true: { ...focusRing, borderColor: '$borderColorFocus' } },
    wrong: { true: { borderColor: '$danger' } },
  } as const,
});

const overTheEdge = { my: -scale.line.hairline } as const;

type BoxedInputProps = ComponentProps<typeof Input> & {
  readonly before?: ReactNode;
  readonly after?: ReactNode;
  readonly wrong?: boolean;
  readonly shrinks?: boolean;
};

export function BoxedInput({
  before,
  after,
  wrong = false,
  shrinks = false,
  onFocus,
  onBlur,
  ...input
}: BoxedInputProps) {
  const [focused, setFocused] = useState(false);
  return (
    <Box focused={focused} wrong={wrong} {...(shrinks ? { shrink: 1, items: 'flex-end' } : {})}>
      {before}
      <Input
        {...typedLook}
        {...overTheEdge}
        flex={1}
        height="auto"
        minH="$true"
        borderWidth={0}
        bg="transparent"
        focusVisibleStyle={{ outlineWidth: 0 }}
        {...input}
        onFocus={(event) => {
          setFocused(true);
          onFocus?.(event);
        }}
        onBlur={(event) => {
          setFocused(false);
          onBlur?.(event);
        }}
      />
      {after ? <XStack {...overTheEdge}>{after}</XStack> : null}
    </Box>
  );
}
