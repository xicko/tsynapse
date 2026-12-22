import { useEffect, useState } from 'react';

export function useOpenFor(duration: number): boolean {
  const [reached, setReached] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setReached(true), duration);
    return () => clearTimeout(timer);
  }, [duration]);
  return reached;
}
