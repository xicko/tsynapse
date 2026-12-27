import { useEffect, useState } from 'react';

import { useScreenReader } from './screen-reader';

export type Telling = 'polite' | 'assertive';

const onceItIsThere = 200;

export function useLiveRegion(telling: Telling): object {
  const isHeard = useScreenReader();
  const [isThere, setIsThere] = useState(false);

  useEffect(() => {
    if (!isHeard) return undefined;
    const timer = setTimeout(() => setIsThere(true), onceItIsThere);
    return () => clearTimeout(timer);
  }, [isHeard]);

  return isHeard && !isThere
    ? { 'aria-live': 'off', accessibilityLiveRegion: 'none' }
    : { 'aria-live': telling, accessibilityLiveRegion: telling };
}
