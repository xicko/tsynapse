import { t } from '@lingui/core/macro';
import { ErrorState, LoadingState, motion } from '@tsynapse/ui';
import { useState } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { useTheme, View } from 'tamagui';

import { keepSight, lastSight } from './last-sight';
import type { MapProblem, MapViewProps } from './map/map-types';
import MapView from './map/map-view';
import { useMapColors } from './use-map-colors';
import { useMapPieces } from './use-map-pieces';

type Presses = 'onPress' | 'onChoose' | 'onMove';

type LocationMapProps = Pick<
  MapViewProps,
  'room' | 'aim' | 'points' | 'chosen' | 'road' | 'repeat' | 'movement' | 'clockAhead' | Presses
>;

const problems: Readonly<Record<MapProblem, string>> = {
  'no-graphics': t`This device cannot draw it. A newer browser may help.`,
  unreachable: t`The hub did not send it.`,
  'not-started': t`It did not start here.`,
};

export function LocationMap(shown: LocationMapProps) {
  const colors = useMapColors();
  const readPiece = useMapPieces();
  const { background } = useTheme();
  const isCalm = useReducedMotion();
  const [begin] = useState(lastSight);
  const [isShown, setShown] = useState(false);
  const [problem, setProblem] = useState<MapProblem>();
  const fail = (next: MapProblem) => {
    setShown(false);
    setProblem(next);
  };

  if (problem) {
    return (
      <ErrorState
        title={t`Could not load the map`}
        message={problems[problem]}
        onRetry={() => setProblem(undefined)}
      />
    );
  }
  return (
    <View flex={1}>
      <MapView
        {...shown}
        dom={{
          style: styles.view,
          contentInsetAdjustmentBehavior: 'never',
          scrollEnabled: false,
          bounces: false,
          onRenderProcessGone: () => fail('unreachable'),
          onContentProcessDidTerminate: () => fail('unreachable'),
        }}
        words={{ map: t`Map`, point: t`Point`, phone: t`The phone` }}
        colors={colors}
        begin={begin}
        readPiece={readPiece}
        onReady={() => setShown(true)}
        onProblem={fail}
        onSight={keepSight}
      />
      <Animated.View
        style={[
          styles.cover,
          {
            backgroundColor: background.val,
            opacity: isShown ? 0 : 1,
            transitionProperty: 'opacity',
            transitionDuration: isCalm ? 0 : motion.relaxed,
          },
        ]}
      >
        {isShown ? null : <LoadingState message={t`Loading the map…`} />}
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  cover: { ...StyleSheet.absoluteFill, pointerEvents: 'none' },
  view: { flex: 1, backgroundColor: 'transparent' },
});
