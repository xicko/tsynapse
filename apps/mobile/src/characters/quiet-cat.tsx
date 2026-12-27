import { useAwake } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { PixelRatio } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { useContentSize } from '@/navigation/layout-store';
import { Guard } from '@/page/guard';
import { useIsFirstOfPage } from '@/queries/missing-parts';

import { characterOf, rowsOf } from './characters';
import { quietScenes, type QuietScene } from './quiet-scenes';
import { Sprite } from './sprite';
import { beat, cellPixels, sharpSize } from './sprite-sheet';

const leastHeight = 480;

type QuietCatProps = { readonly scene: QuietScene };

function useCellOf(scene: QuietScene): number {
  const moments = quietScenes[scene];
  const isAwake = useAwake();
  const isCalm = useReducedMotion();
  const [place, setPlace] = useState(0);
  const isOver = place >= moments.length - 1;
  const moves = isAwake && !isCalm && !isOver;
  const moment = moves ? moments[place] : moments.at(-1);
  const beats = moment?.beats ?? 0;

  useEffect(() => {
    if (!moves) return undefined;
    const timer = setTimeout(() => setPlace(place + 1), beats * beat);
    return () => clearTimeout(timer);
  }, [moves, place, beats]);

  return moment?.cell ?? 0;
}

function Cat({ scene }: QuietCatProps) {
  const cat = characterOf('chinchilla-cat');
  const cell = useCellOf(scene);
  const { height } = useContentSize();
  if (!cat || height < leastHeight) return null;
  return (
    <View aria-hidden pointerEvents="none" testID={`quiet cat ${scene}`}>
      <Sprite
        source={cat.source}
        rows={rowsOf(cat)}
        cells={[cell]}
        size={sharpSize(cellPixels, PixelRatio.get())}
        phase={0}
        moves={false}
        smooth={false}
      />
    </View>
  );
}

const Nothing = () => null;

export function LoneCat(props: QuietCatProps) {
  return (
    <Guard instead={Nothing}>
      <Cat {...props} />
    </Guard>
  );
}

export function QuietCat(props: QuietCatProps) {
  return useIsFirstOfPage() ? <LoneCat {...props} /> : null;
}
