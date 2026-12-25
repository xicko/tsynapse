import { useEffect, useState, type RefObject } from 'react';

import type { Seen } from './sight';

export function useInView(part: RefObject<Seen | null>, watches: boolean): boolean {
  const [isSeen, setIsSeen] = useState(true);

  useEffect(() => {
    const element = part.current;
    if (!watches || !(element instanceof Element) || !('IntersectionObserver' in globalThis)) {
      return undefined;
    }
    const observer = new IntersectionObserver((entries) =>
      setIsSeen(entries.at(-1)?.isIntersecting ?? true),
    );
    observer.observe(element);
    return () => observer.disconnect();
  }, [part, watches]);

  return isSeen;
}
