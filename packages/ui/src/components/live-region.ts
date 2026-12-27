import { useEffect, useState } from 'react';

import { useScreenReader } from './screen-reader';

export type Telling = 'polite' | 'assertive' | 'off';

const onceItIsThere = 200;
const silent = { 'aria-live': 'off', accessibilityLiveRegion: 'none' };

export function useLiveRegion(telling: Telling, onlyChanges = false): object {
  const isHeard = useScreenReader();
  const [isThere, setIsThere] = useState(false);

  useEffect(() => {
    if (!isHeard) return undefined;
    const timer = setTimeout(() => setIsThere(true), onceItIsThere);
    return () => clearTimeout(timer);
  }, [isHeard]);

  const comesLater = isHeard && !isThere && !onlyChanges;
  if (telling === 'off' || comesLater) return silent;
  return { 'aria-live': telling, accessibilityLiveRegion: telling };
}
