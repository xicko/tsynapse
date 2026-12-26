import { useEffect, useEffectEvent, useState } from 'react';

import { useAppVisible } from '@/features/agents/sessions/use-app-visible';

import type { ReaderViewProps } from './reader-types';

type Read = ReaderViewProps['readPart'];

const longestSilence = 20_000;

export function usePatience(isWaiting: boolean, read: Read, onOver: () => void): Read {
  const [underWay, setUnderWay] = useState(0);
  const isSilent = useAppVisible() && isWaiting && underWay === 0;
  const giveUp = useEffectEvent(onOver);

  useEffect(() => {
    if (!isSilent) return undefined;
    const timer = setTimeout(giveUp, longestSilence);
    return () => clearTimeout(timer);
  }, [isSilent]);

  return async (begin, end) => {
    if (!isWaiting) return read(begin, end);
    setUnderWay((parts) => parts + 1);
    try {
      return await read(begin, end);
    } finally {
      setUnderWay((parts) => parts - 1);
    }
  };
}
