import { useEffect } from 'react';

import { scrollbarLook } from './look';
import { watchScrolling } from './watch-scrolling';

const canHideNative = () => CSS.supports('selector(::-webkit-scrollbar)');

function watchWithFinePointer(): () => void {
  const finePointer = matchMedia('(hover: hover) and (pointer: fine)');
  let stop: (() => void) | undefined;
  const follow = () => {
    stop?.();
    stop = finePointer.matches && canHideNative() ? watchScrolling() : undefined;
  };
  follow();
  finePointer.addEventListener('change', follow);
  return () => {
    finePointer.removeEventListener('change', follow);
    stop?.();
  };
}

export function ScrollbarHost() {
  useEffect(watchWithFinePointer, []);
  return (
    <style href="scrollbar" precedence="low">
      {scrollbarLook}
    </style>
  );
}
