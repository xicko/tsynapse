import { useState, type ComponentProps } from 'react';
import { View } from 'tamagui';

import { focusRing } from '../../theme/focus-ring';

type MarkedFocusProps = Omit<ComponentProps<'div'>, 'onFocus'>;

export function MarkedFocus({ style, onBlur, ...props }: MarkedFocusProps) {
  const [isMarked, setMarked] = useState(false);
  return (
    <>
      <div
        {...props}
        style={{ ...style, outline: 'none' }}
        onFocus={({ target, currentTarget }) =>
          setMarked(target === currentTarget && target.matches(':focus-visible'))
        }
        onBlur={(event) => {
          setMarked(false);
          onBlur?.(event);
        }}
      />
      {isMarked ? (
        <View position="absolute" inset="$0" rounded="$4" pointerEvents="none" {...focusRing} />
      ) : null}
    </>
  );
}
