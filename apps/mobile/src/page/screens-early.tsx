import { useIsFetching } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { Platform } from 'react-native';

import { bringScreens } from './new-page-files';

const calm = 3_000;
const pause = 60_000;

export function ScreensEarly() {
  const isBusy = useIsFetching() > 0;
  const [isDone, setIsDone] = useState(Platform.OS !== 'web');
  const [wait, setWait] = useState(calm);

  useEffect(() => {
    if (isDone || isBusy) return undefined;
    const timer = setTimeout(() => {
      setIsDone(true);
      bringScreens().catch(() => {
        setWait(pause);
        setIsDone(false);
      });
    }, wait);
    return () => clearTimeout(timer);
  }, [isDone, isBusy, wait]);

  return null;
}
