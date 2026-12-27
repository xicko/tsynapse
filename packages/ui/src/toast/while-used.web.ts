import type { SyntheticEvent } from 'react';

import { countToastDown, holdToast } from './current-toast';

const goOnUnless =
  (used: ':hover' | ':focus-within') =>
  ({ currentTarget }: SyntheticEvent): void => {
    if (!currentTarget.matches(used)) countToastDown();
  };

export const whileUsed: object = {
  onPointerEnter: holdToast,
  onFocus: holdToast,
  onPointerLeave: goOnUnless(':focus-within'),
  onBlur: goOnUnless(':hover'),
};
