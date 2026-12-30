import { useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';

import { scale } from '../theme/scale';

const canHover = () => Platform.OS !== 'web' || window.matchMedia('(hover: hover)').matches;

export function useForFingers(): boolean {
  const { width } = useWindowDimensions();
  return Platform.OS !== 'web' || width < scale.width.wide || !canHover();
}

export function useTouched(tellsPress = true) {
  const [isUnder, setIsUnder] = useState(false);
  const [isPressed, setIsPressed] = useState(false);
  const ofPress = {
    onPressIn: () => setIsPressed(true),
    onPressOut: () => setIsPressed(false),
  };
  return {
    isTouched: isUnder || isPressed,
    watches: {
      onHoverIn: () => setIsUnder(canHover()),
      onHoverOut: () => setIsUnder(false),
      ...(tellsPress ? ofPress : {}),
    },
  };
}
