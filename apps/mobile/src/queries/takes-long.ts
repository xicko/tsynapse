import { useEffect, useState } from 'react';

export const long = 8_000;

export function useTakesLong(isWaiting: boolean): boolean {
  const [isLong, setLong] = useState(false);

  useEffect(() => {
    if (!isWaiting) return undefined;
    const timer = setTimeout(() => setLong(true), long);
    return () => {
      clearTimeout(timer);
      setLong(false);
    };
  }, [isWaiting]);

  return isWaiting && isLong;
}
