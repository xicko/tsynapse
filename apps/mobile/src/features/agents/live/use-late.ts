import { useEffect, useState } from 'react';

export function useLate<Value>(value: Value, waits: number): Value {
  const [shown, setShown] = useState(value);
  const isSame = Object.is(shown, value);
  if (waits === 0 && !isSame) setShown(value);

  useEffect(() => {
    if (isSame || waits === 0) return undefined;
    const timer = setTimeout(() => setShown(value), waits);
    return () => clearTimeout(timer);
  }, [isSame, value, waits]);

  return waits === 0 ? value : shown;
}
