import { useIsFocused } from 'expo-router';
import { useEffect, useEffectEvent } from 'react';
import { BackHandler } from 'react-native';

export type SelectionKeys = {
  readonly clear: () => void;
  readonly chooseAll: () => void;
  readonly remove: () => void;
};

export function useSelectionKeys({ clear }: SelectionKeys): void {
  const inFront = useIsFocused();
  const goBack = useEffectEvent(() => {
    clear();
    return true;
  });
  useEffect(() => {
    if (!inFront) return undefined;
    const back = BackHandler.addEventListener('hardwareBackPress', () => goBack());
    return () => back.remove();
  }, [inFront]);
}
