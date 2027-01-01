import { useEffect, useState } from 'react';

const isInFront = () => document.visibilityState === 'visible' && document.hasFocus();

export function useCameToFront(): number {
  const [cameAt, setCameAt] = useState(Date.now);
  useEffect(() => {
    let wasAway = !isInFront();
    const look = () => {
      const isAway = !isInFront();
      if (wasAway && !isAway) setCameAt(Date.now());
      wasAway = isAway;
    };
    window.addEventListener('focus', look);
    window.addEventListener('blur', look);
    document.addEventListener('visibilitychange', look);
    return () => {
      window.removeEventListener('focus', look);
      window.removeEventListener('blur', look);
      document.removeEventListener('visibilitychange', look);
    };
  }, []);
  return cameAt;
}
