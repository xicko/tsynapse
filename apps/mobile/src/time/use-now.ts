import { useEffect, useState } from 'react';

const halfAMinute = 30_000;

export function useNow(interval = halfAMinute): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), interval);
    return () => clearInterval(timer);
  }, [interval]);
  return now;
}
