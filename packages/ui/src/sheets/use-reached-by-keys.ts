import { useState, type RefObject } from 'react';

import { focusRing } from '../theme/focus-ring';
import { focusable } from './use-focus-inside';

const takesTheFocus = [focusable, 'a[href]'].join(', ');

export function useReachedByKeys(body: RefObject<HTMLElement | null>, label: string) {
  const [isStop, setStop] = useState(false);
  const measure = () => {
    const part = body.current;
    if (!part) return;
    setStop(part.scrollHeight > part.clientHeight && !part.querySelector(takesTheFocus));
  };
  const stop = { role: 'group', 'aria-label': label, tabIndex: 0, focusVisibleStyle: focusRing };
  return { measure, stop: isStop ? (stop as object) : {} };
}
