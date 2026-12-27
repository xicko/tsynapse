import type { SyntheticEvent } from 'react';

import { countToastDown, holdToast } from './current-toast';

function goOn({ currentTarget }: SyntheticEvent): void {
  if (!currentTarget.matches(':hover, :focus-within')) countToastDown();
}

export const whileUsed: object = {
  onPointerEnter: holdToast,
  onFocus: holdToast,
  onPointerLeave: goOn,
  onBlur: goOn,
};
