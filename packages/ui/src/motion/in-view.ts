import { useEffect, useState, type RefObject } from 'react';

import { isWithin, useSight, type Seen } from './sight';

export function useInView(part: RefObject<Seen | null>, watches: boolean): boolean {
  const sight = useSight();
  const [isSeen, setIsSeen] = useState(true);

  useEffect(() => {
    if (!watches || !sight) return undefined;
    const look = () => {
      const frame = sight.frame()?.getBoundingClientRect?.();
      const box = part.current?.getBoundingClientRect?.();
      setIsSeen(!frame || !box || isWithin(box, frame));
    };
    look();
    return sight.watch(look);
  }, [part, watches, sight]);

  return isSeen;
}
