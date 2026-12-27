import { motion, scale, settleCurve } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform, View } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { useTheme } from 'tamagui';

const widest = scale.size[11];
const widthOfLetter = 0.32;
const belowBaseline = 0.27;
const restsAfter = 60;
const inTheLine =
  Platform.OS === 'web' ? ({ userSelect: 'none', display: 'inline-flex' } as object) : {};

const nextOf = { fresh: 'leaving', leaving: 'gone' } as const;
const lasts = { fresh: restsAfter, leaving: motion.standard + 40 } as const;

type Edge = {
  readonly at: string;
  readonly from: number;
  readonly phase: 'fresh' | 'leaving' | 'gone';
};

function moveTo(at: string, edge: Edge, grows: boolean): Edge {
  if (!grows) return { ...edge, at };
  return { at, from: edge.phase === 'fresh' ? edge.from : edge.at.length, phase: 'fresh' };
}

function useEdge(at: string, grows: boolean): Edge {
  const [edge, setEdge] = useState<Edge>({ at, from: 0, phase: grows ? 'fresh' : 'gone' });
  if (edge.at !== at) setEdge(moveTo(at, edge, grows));

  useEffect(() => {
    if (edge.phase === 'gone') return undefined;
    const next = { ...edge, phase: nextOf[edge.phase] };
    const timer = setTimeout(() => setEdge(next), lasts[edge.phase]);
    return () => clearTimeout(timer);
  }, [edge]);

  return edge;
}

type SoftEdgeProps = {
  readonly at: string;
  readonly grows: boolean;
  readonly lineHeight: number;
};

export function SoftEdge({ at, grows, lineHeight }: SoftEdgeProps) {
  const { background } = useTheme();
  const isCalm = useReducedMotion();
  const { from, phase } = useEdge(at, grows);
  if (isCalm || phase === 'gone') return null;
  const paper = background.val;
  const newWidth = Math.max(0, at.length - from) * widthOfLetter * lineHeight;
  return (
    <View
      aria-hidden
      pointerEvents="none"
      style={{ width: 0, height: scale.line.hairline, ...inTheLine }}
    >
      <Animated.View
        style={{
          position: 'absolute',
          right: 0,
          bottom: -belowBaseline * lineHeight,
          width: Math.min(widest, newWidth),
          height: lineHeight,
          backgroundImage: `linear-gradient(to right, ${paper}00, ${paper}d9)`,
          opacity: phase === 'fresh' ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: phase === 'fresh' ? 0 : motion.standard,
          transitionTimingFunction: settleCurve,
        }}
      />
    </View>
  );
}
