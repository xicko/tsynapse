import { useCallback, useState } from 'react';

export function useOpened<Key>() {
  const [opened, setOpened] = useState<ReadonlySet<Key>>(() => new Set());
  const toggle = useCallback(
    (key: Key) =>
      setOpened((before) => {
        const next = new Set(before);
        if (!next.delete(key)) next.add(key);
        return next;
      }),
    [],
  );
  return { opened, toggle };
}
