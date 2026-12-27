import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Text, View } from 'tamagui';

import { placeBeside } from '../components/place-beside';
import { scale } from '../theme/scale';
import { shadow } from '../theme/shadows';

import { watchHints, type Hint } from './watch-hints';

const edge = scale.space[2];
const gap = scale.space[1.5];

function HintBox({ text, beside }: Hint) {
  const box = useRef<HTMLElement>(null);
  const [place, setPlace] = useState({ left: beside.left, top: beside.bottom + gap });

  useLayoutEffect(() => {
    if (!box.current) return;
    const { offsetWidth: width, offsetHeight: height } = box.current;
    const within = {
      left: edge,
      top: edge,
      width: window.innerWidth - 2 * edge,
      height: window.innerHeight - 2 * edge,
    };
    setPlace(placeBeside({ beside, size: { width, height }, within, gap }));
  }, [beside]);

  return (
    <View
      ref={box as never}
      animation="quick"
      animateOnly={['opacity']}
      enterStyle={{ opacity: 0 }}
      opacity={1}
      aria-hidden
      role="tooltip"
      position={'fixed' as never}
      {...place}
      z="$hint"
      width={'max-content' as never}
      maxW="$width.short"
      px="$2"
      py="$1"
      rounded="$3"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      bg="$raised"
      boxShadow={shadow.hint}
      pointerEvents="none"
    >
      <Text fontSize="$2" color="$color">
        {text}
      </Text>
    </View>
  );
}

export function HintHost() {
  const [hint, setHint] = useState<Hint>();
  useEffect(() => watchHints(setHint), []);
  return hint ? <HintBox {...hint} /> : null;
}
