import {
  createContext,
  use,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type ComponentRef,
  type ReactNode,
} from 'react';
import {
  PixelRatio,
  useWindowDimensions,
  View,
  type LayoutChangeEvent,
  type ViewStyle,
} from 'react-native';

import { growthOfLetters } from '../theme/letters';
import { scale } from '../theme/scale';
import { boxOf } from './measured';
import type { Box } from './place-beside';

type CountLines = (frame: Box) => number;

type Look =
  | { readonly step: 'with' }
  | { readonly step: 'without'; readonly linesWith: number }
  | { readonly step: 'settled'; readonly shows: boolean };

type Seen = {
  readonly letters: number;
  readonly texts: number;
  readonly lines: number;
};

type Need = {
  readonly leastLetters: number;
  readonly inOneLine: boolean;
};

const settled = (shows: boolean): Look => ({ step: 'settled', shows });

export function nextLook(look: Look, { letters, texts, lines }: Seen, need: Need): Look {
  if (look.step === 'settled') return look;
  if (look.step === 'without') return settled(lines >= look.linesWith);
  if (letters < need.leastLetters) return settled(false);
  if (lines <= texts) return settled(true);
  return need.inOneLine ? settled(false) : { step: 'without', linesWith: lines };
}

type Room = {
  readonly shows: boolean;
  readonly watch: (count: CountLines) => () => void;
};

const endless: Room = { shows: true, watch: () => () => undefined };
const RoomHere = createContext(endless);

export const useRoomForPictures = () => use(RoomHere);

const mostGrowth = 1.3;

export function growthOfPictures(): number {
  return Math.min(growthOfLetters(), mostGrowth);
}

export const heightOfLine = () => scale.lineHeight.true * PixelRatio.getFontScale();

export function linesOf(text: unknown): number {
  return Math.round((boxOf(text)?.height ?? 0) / heightOfLine());
}

function useRoom({ leastLetters, inOneLine }: Need) {
  const { fontScale } = useWindowDimensions();
  const frame = useRef<ComponentRef<typeof View>>(null);
  const texts = useRef(new Set<CountLines>());
  const width = useRef<number>(undefined);
  const [look, setLook] = useState<Look>({ step: 'with' });
  const [seenScale, setSeenScale] = useState(fontScale);
  if (seenScale !== fontScale) {
    setSeenScale(fontScale);
    setLook({ step: 'with' });
  }

  useLayoutEffect(() => {
    const box = boxOf(frame.current);
    width.current ??= box?.width ?? 0;
    if (!box?.width) return;
    const seen = {
      letters: box.width / (scale.fontSize.true * PixelRatio.getFontScale()),
      texts: texts.current.size,
      lines: [...texts.current].reduce((sum, count) => sum + count(box), 0),
    };
    setLook(nextLook(look, seen, { leastLetters, inOneLine }));
  }, [look, leastLetters, inOneLine]);

  const watch = useCallback((count: CountLines) => {
    const again = () => {
      if (width.current !== undefined) setLook({ step: 'with' });
    };
    texts.current.add(count);
    again();
    return () => {
      texts.current.delete(count);
      again();
    };
  }, []);

  const onLayout = ({ nativeEvent }: LayoutChangeEvent) => {
    const { width: next } = nativeEvent.layout;
    const before = width.current ?? 0;
    width.current = next;
    if (Math.abs(next - before) >= 1) setLook({ step: 'with' });
  };

  const shows = look.step === 'settled' ? look.shows : look.step === 'with';
  return { frame, onLayout, room: useMemo(() => ({ shows, watch }), [shows, watch]) };
}

type RoomForPicturesProps = Partial<Need> & {
  readonly style?: ViewStyle;
  readonly children: ReactNode;
};

export function RoomForPictures({
  leastLetters = 0,
  inOneLine = false,
  style,
  children,
}: RoomForPicturesProps) {
  const { frame, onLayout, room } = useRoom({ leastLetters, inOneLine });
  return (
    <View ref={frame} onLayout={onLayout} style={style}>
      <RoomHere value={room}>{children}</RoomHere>
    </View>
  );
}
