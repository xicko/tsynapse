import { growthOfLetters, hasLargeLetters, scale, UnseenWhile, useUnseen } from '@tsynapse/ui';
import { createContext, use, useCallback, useEffect, useState, type ReactNode } from 'react';
import type { LayoutChangeEvent } from 'react-native';

import { useIsLow } from '../room-for-field';

import { createFoldingHead, type FoldingHead, type Hold, type Part } from './folding-head';

const linesToRead = 5;
const arrivesWithin = 300;

export const roomAtTheEnd = scale.size[11];
export const roomToRead = () => linesToRead * scale.lineHeight[4] * growthOfLetters();

const Head = createContext<FoldingHead | undefined>(undefined);
const IsFolded = createContext(false);
const IsShort = createContext(false);
const TellsHeight = createContext<((height: number) => void) | undefined>(undefined);

export const useIsHeadFolded = () => use(IsFolded);
export const useFoldingHead = () => use(Head);
export const useTellHeight = () => use(TellsHeight);

export function useIsCramped(): boolean {
  const isFolded = useIsHeadFolded();
  const isShort = use(IsShort);
  return useIsLow() || isFolded || isShort;
}

export function useHoldsHead(why: Hold, isHeld: boolean): void {
  const head = use(Head);
  useEffect(() => {
    head?.hold(why, isHeld);
    return () => head?.hold(why, false);
  }, [head, why, isHeld]);
}

export function useFoldingPart(name: Part, isThere: boolean) {
  const head = use(Head);
  const isFolded = use(IsFolded);
  useEffect(() => {
    if (isThere) head?.expect(name);
    else head?.part(name, 0);
  }, [head, name, isThere]);
  return {
    isShown: isThere && !isFolded,
    onLayout: ({ nativeEvent }: LayoutChangeEvent) => head?.part(name, nativeEvent.layout.height),
  };
}

type RoomToReadProps = { readonly hasRequest: boolean; readonly children: ReactNode };

export function RoomToRead({ hasRequest, children }: RoomToReadProps) {
  const [isFolded, setIsFolded] = useState(false);
  const [head] = useState(() => createFoldingHead({ least: roomToRead, onChange: setIsFolded }));
  const [hasArrived, setHasArrived] = useState(false);
  const [isShort, setIsShort] = useState(false);
  const mayFold = hasRequest || hasLargeLetters();
  const isLow = useIsLow();
  const isArriving = useUnseen() || !hasArrived;

  useEffect(() => head.arrives(isArriving), [head, isArriving]);
  useEffect(() => head.allow(mayFold), [head, mayFold]);
  useEffect(() => head.page(isLow), [head, isLow]);
  useEffect(() => {
    const timer = setTimeout(() => setHasArrived(true), arrivesWithin);
    return () => {
      clearTimeout(timer);
      head.stop();
    };
  }, [head]);

  const tellHeight = useCallback(
    (height: number) => {
      head.conversation(height);
      setIsShort(height < roomToRead() + roomAtTheEnd);
    },
    [head],
  );

  return (
    <Head value={head}>
      <TellsHeight value={tellHeight}>
        <IsFolded value={isFolded}>
          <IsShort value={isShort}>
            <UnseenWhile unseen={!hasArrived}>{children}</UnseenWhile>
          </IsShort>
        </IsFolded>
      </TellsHeight>
    </Head>
  );
}

export function InTheDetails({ children }: { readonly children: ReactNode }) {
  return (
    <Head value={undefined}>
      <IsFolded value={false}>{children}</IsFolded>
    </Head>
  );
}
