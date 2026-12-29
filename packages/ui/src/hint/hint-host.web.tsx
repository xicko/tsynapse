import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Portal, type TamaguiElement } from 'tamagui';

import { placeBeside } from '../components/place-beside';
import { edgeOfHints as edge, gapOfHints as gap, HintFrame, HintText } from './hint-look';
import { watchHints, type Hint } from './watch-hints';

const aboveEverything = { zIndex: '$hint' } as const;
const asWideAsItsText: object = { position: 'fixed', width: 'max-content' };

function HintBox({ text, beside }: Hint) {
  const box = useRef<TamaguiElement>(null);
  const [place, setPlace] = useState({ left: beside.left, top: beside.bottom + gap });

  useLayoutEffect(() => {
    if (!(box.current instanceof HTMLElement)) return;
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
    <HintFrame
      ref={box}
      animation="quick"
      animateOnly={['opacity']}
      enterStyle={{ opacity: 0 }}
      opacity={1}
      role="tooltip"
      {...place}
      {...asWideAsItsText}
    >
      <HintText>{text}</HintText>
    </HintFrame>
  );
}

export function HintHost() {
  const [hint, setHint] = useState<Hint>();
  useEffect(() => watchHints(setHint), []);
  return hint ? (
    <Portal {...aboveEverything}>
      <HintBox {...hint} />
    </Portal>
  ) : null;
}

export function HintHostInside() {
  return null;
}
