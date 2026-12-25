import { motion, settle } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform, View } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { useTheme } from 'tamagui';

const width = 96;
const belowBaseline = 0.27;
const restsAfter = 60;
const curve = cubicBezier(...settle);
const unselectable = Platform.OS === 'web' ? { userSelect: 'none' as const } : {};

const nextOf = { fresh: 'leaving', leaving: 'gone' } as const;
const lasts = { fresh: restsAfter, leaving: motion.standard + 40 } as const;

type Edge = { readonly at: string; readonly phase: 'fresh' | 'leaving' | 'gone' };

function useEdge(at: string, grows: boolean): Edge['phase'] {
  const [edge, setEdge] = useState<Edge>({ at, phase: 'gone' });
  if (edge.at !== at) setEdge({ at, phase: grows ? 'fresh' : edge.phase });

  useEffect(() => {
    if (edge.phase === 'gone') return undefined;
    const next = { at: edge.at, phase: nextOf[edge.phase] };
    const timer = setTimeout(() => setEdge(next), lasts[edge.phase]);
    return () => clearTimeout(timer);
  }, [edge]);

  return edge.phase;
}

type SoftEdgeProps = {
  readonly at: string;
  readonly grows: boolean;
  readonly lineHeight: number;
};

export function SoftEdge({ at, grows, lineHeight }: SoftEdgeProps) {
  const { background } = useTheme();
  const isCalm = useReducedMotion();
  const phase = useEdge(at, grows);
  if (isCalm || phase === 'gone') return null;
  const paper = background.val;
  return (
    <View aria-hidden pointerEvents="none" style={{ width: 0, height: 1, ...unselectable }}>
      <Animated.View
        style={{
          position: 'absolute',
          right: 0,
          bottom: -belowBaseline * lineHeight,
          width,
          height: lineHeight,
          backgroundImage: `linear-gradient(to right, ${paper}00, ${paper}d9)`,
          opacity: phase === 'fresh' ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: phase === 'fresh' ? 0 : motion.standard,
          transitionTimingFunction: curve,
        }}
      />
    </View>
  );
}
