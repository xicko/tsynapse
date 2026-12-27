import { FadeIn, UnseenWhile } from '@tsynapse/ui';
import { createContext, use, useEffect, useState, type ReactElement, type ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { AwaitedParts, useAwaitedParts } from './awaited-parts';
import { WaitingState } from './waiting-state';

const patience = 400;
const drawsWithin = 80;
const page = { flex: 1, minHeight: 0 } as const;

const IsShown = createContext(true);

function useHold(isHere: boolean, still: boolean) {
  const { parts, count } = useAwaitedParts();
  const [isOver, setOver] = useState(still);
  const [wasHeld, setWasHeld] = useState(false);
  const mayHold = isHere && !isOver;
  if (mayHold && count > 0 && !wasHeld) setWasHeld(true);
  const isComplete = wasHeld && count === 0;

  useEffect(() => {
    if (!mayHold) return undefined;
    const timer = setTimeout(() => setOver(true), wasHeld ? patience : 0);
    return () => clearTimeout(timer);
  }, [mayHold, wasHeld]);

  useEffect(() => {
    if (!mayHold || !isComplete) return undefined;
    const timer = setTimeout(() => setOver(true), drawsWithin);
    return () => clearTimeout(timer);
  }, [mayHold, isComplete]);

  return { parts, isHeld: mayHold && wasHeld };
}

type ArrivesTogetherProps = {
  readonly loading: string;
  readonly shape?: ReactElement | undefined;
  readonly still?: boolean;
  readonly children: ReactNode;
};

export function ArrivesTogether({ loading, shape, still = false, children }: ArrivesTogetherProps) {
  const isHere = children !== undefined;
  const { parts, isHeld } = useHold(isHere, still);
  return (
    <View style={page}>
      {isHere ? (
        <AwaitedParts value={parts}>
          <IsShown value={!isHeld}>
            <UnseenWhile unseen={isHeld}>
              <FadeIn still={still || shape !== undefined} waits={isHeld} style={page}>
                {children}
              </FadeIn>
            </UnseenWhile>
          </IsShown>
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
  const isShown = use(IsShown);
  const [cameLate, setCameLate] = useState(isHere ? false : undefined);
  if (isHere && cameLate === undefined) setCameLate(isShown);
  return cameLate ?? false;
}

export function useBelongsHere(isHere: boolean, onlyIf: WhenItComes | undefined): boolean {
  const cameLate = useCameLate(isHere);
  return isHere && (onlyIf === undefined || (onlyIf === 'late') === cameLate);
}
