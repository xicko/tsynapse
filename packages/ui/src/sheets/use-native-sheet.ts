import type { TrueSheet } from '@lodev09/react-native-true-sheet';
import { useEffect, useLayoutEffect, useRef } from 'react';
import { useReducedMotion } from 'react-native-reanimated';

import { useSheetAround } from './shown-sheets';

export function useNativeSheet() {
  const { isClosing, leave } = useSheetAround();
  const isCalm = useReducedMotion();
  const ref = useRef<TrueSheet>(null);
  const isOpen = useRef(false);

  useEffect(() => {
    if (isClosing) void ref.current?.dismiss(!isCalm).then(leave, leave);
  }, [isClosing, isCalm, leave]);

  useLayoutEffect(() => {
    const sheet = ref.current;
    return () => {
      if (isOpen.current) void sheet?.dismiss(false);
    };
  }, []);

  return {
    ref,
    initialDetentAnimated: !isCalm,
    onWillPresent: () => {
      isOpen.current = true;
    },
    onDidDismiss: () => {
      isOpen.current = false;
      leave();
    },
  };
}
