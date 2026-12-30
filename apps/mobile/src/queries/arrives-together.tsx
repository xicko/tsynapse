import { afterTwoFrames, FadeIn, UnseenWhile } from '@tsynapse/ui';
import { createContext, use, useEffect, useState, type ReactElement, type ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { AwaitedParts, useAwaitedParts } from './awaited-parts';
import { useTellSeen, useTellWaiting } from './missing-parts';
import { WaitingState } from './waiting-state';

const patience = 320;
const drawsWithin = 50;
const page = { flex: 1, minHeight: 0 } as const;

const TakesNoMore = createContext(true);

function useHold(isHere: boolean) {
  const { parts, count } = useAwaitedParts();
  const [isOver, setOver] = useState(false);
  const [wasHeld, setWasHeld] = useState(false);
  const [takesNoMore, setTakesNoMore] = useState(false);
  const mayHold = isHere && !isOver;
  if (mayHold && count > 0 && !wasHeld) setWasHeld(true);
  const isComplete = wasHeld && (count === 0 || takesNoMore);

  useEffect(() => {
    if (!mayHold) return undefined;
    const timer = wasHeld
      ? setTimeout(() => setTakesNoMore(true), patience)
      : setTimeout(() => setOver(true), 0);
    return () => clearTimeout(timer);
  }, [mayHold, wasHeld]);

  useEffect(() => {
    if (!mayHold || !isComplete) return undefined;
    let cancel = () => clearTimeout(timer);
    const timer = setTimeout(() => {
      cancel = afterTwoFrames(() => setOver(true));
    }, drawsWithin);
    return () => cancel();
  }, [mayHold, isComplete]);

  useTellSeen(isHere && isOver);

  const isHeld = mayHold && wasHeld;
  return { parts, isHeld, wasHeld, takesNoMore: takesNoMore || !isHeld };
}

type ArrivesTogetherProps = {
  readonly loading: string;
  readonly shape?: ReactElement | undefined;
  readonly still?: boolean;
  readonly children: ReactNode;
};

export function ArrivesTogether({ loading, shape, still = false, children }: ArrivesTogetherProps) {
  const isHere = children !== undefined;
  const { parts, isHeld, wasHeld, takesNoMore } = useHold(isHere);
  useTellWaiting(!isHere || isHeld);
  const isStill = shape !== undefined || (still && !wasHeld);
  return (
    <View style={page}>
      {isHere ? (
        <AwaitedParts value={parts}>
          <TakesNoMore value={takesNoMore}>
            <UnseenWhile unseen={isHeld}>
              <FadeIn still={isStill} waits={isHeld} style={page}>
                {children}
              </FadeIn>
            </UnseenWhile>
          </TakesNoMore>
        </AwaitedParts>
      ) : null}
      {!isHere || isHeld ? (
        <View style={isHere ? StyleSheet.absoluteFill : page}>
          <WaitingState message={loading} shape={shape} />
        </View>
      ) : null}
    </View>
  );
}

export type WhenItComes = 'in time' | 'late';

export function useCameLate(isHere: boolean): boolean {
  const takesNoMore = use(TakesNoMore);
  const [cameLate, setCameLate] = useState(isHere ? false : undefined);
  if (isHere && cameLate === undefined) setCameLate(takesNoMore);
  return cameLate ?? false;
}

export function useBelongsHere(isHere: boolean, onlyIf: WhenItComes | undefined): boolean {
  const cameLate = useCameLate(isHere);
  return isHere && (onlyIf === undefined || (onlyIf === 'late') === cameLate);
}
