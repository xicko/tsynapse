import { useEffect, useRef, useState } from 'react';

const longestLanding = 1_000;

export function useLanding(isThere: () => boolean) {
  const [hasLanded, setHasLanded] = useState(false);
  const isReady = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  const look = () => {
    if (!hasLanded && isReady.current && isThere()) setHasLanded(true);
  };

  return {
    hasLanded,
    look,
    ready: () => {
      isReady.current = true;
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setHasLanded(true), longestLanding);
      look();
    },
  };
}
