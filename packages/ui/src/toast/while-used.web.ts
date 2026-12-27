import type { SyntheticEvent } from 'react';

import { countToastDown, holdToast } from './current-toast';

function leave({ currentTarget }: SyntheticEvent): void {
  if (!currentTarget.matches(':focus-within')) countToastDown();
}

export const whileUsed: object = {
  onPointerMove: holdToast,
  onFocus: holdToast,
  onPointerLeave: leave,
  onBlur: countToastDown,
};
