import { growthOfLetters, scale, UnseenWhile } from '@tsynapse/ui';
import { createContext, use, useCallback, useEffect, useState, type ReactNode } from 'react';

import { useIsLow } from '../room-for-field';

const linesToRead = 5;
const arrivesWithin = 300;

export const roomAtTheEnd = scale.size[11];
export const roomToRead = () => linesToRead * scale.lineHeight[4] * growthOfLetters();

const IsShort = createContext(false);
const TellsHeight = createContext<((height: number) => void) | undefined>(undefined);

export const useTellHeight = () => use(TellsHeight);

export function useIsCramped(): boolean {
  const isShort = use(IsShort);
  return useIsLow() || isShort;
}

export function RoomToRead({ children }: { readonly children: ReactNode }) {
  const [hasArrived, setHasArrived] = useState(false);
  const [isShort, setIsShort] = useState(false);

  useEffect(() => {
    const timer = setTimeout(() => setHasArrived(true), arrivesWithin);
    return () => clearTimeout(timer);
  }, []);

  const tellHeight = useCallback(
    (height: number) => setIsShort(height < roomToRead() + roomAtTheEnd),
    [],
  );

  return (
    <TellsHeight value={tellHeight}>
      <IsShort value={isShort}>
        <UnseenWhile unseen={!hasArrived}>{children}</UnseenWhile>
      </IsShort>
    </TellsHeight>
  );
}
