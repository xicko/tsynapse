import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Text, View } from 'tamagui';

import { shadow } from '../theme/shadows';

import { watchHints, type Hint } from './watch-hints';

const edge = 8;
const gap = 6;

function HintBox({ text, beside }: Hint) {
  const box = useRef<HTMLElement>(null);
  const [place, setPlace] = useState({ left: beside.left, top: beside.bottom + gap });

  useLayoutEffect(() => {
    if (!box.current) return;
    const { offsetWidth: width, offsetHeight: height } = box.current;
    const middle = beside.left + beside.width / 2 - width / 2;
    const below = beside.bottom + gap;
    const hasRoomBelow = below + height + edge <= window.innerHeight;
    setPlace({
      left: Math.max(edge, Math.min(middle, window.innerWidth - width - edge)),
      top: hasRoomBelow ? below : Math.max(edge, beside.top - gap - height),
    });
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
      maxW={260}
      px="$2"
      py="$1"
      rounded="$3"
      borderWidth={1}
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
