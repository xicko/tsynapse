import { useEffect, useState, type ReactNode } from 'react';
import { Spinner, View } from 'tamagui';

import { FadeIn } from './fade-in';
import { shortWait } from './pressable';

function useTakesLonger(busy: boolean): boolean {
  const [longer, setLonger] = useState(false);
  if (!busy && longer) setLonger(false);
  useEffect(() => {
    if (!busy) return undefined;
    const timer = setTimeout(() => setLonger(true), shortWait);
    return () => clearTimeout(timer);
  }, [busy]);
  return busy && longer;
}

type RingOverProps = { readonly busy: boolean; readonly children: ReactNode };

export function RingOver({ busy, children }: RingOverProps) {
  const shown = useTakesLonger(busy);
  return (
    <View shrink={1} minW={0} maxW="100%" items="center" justify="center">
      <View
        animation="quick"
        animateOnly={['opacity']}
        flexDirection="row"
        items="center"
        gap="$2"
        maxW="100%"
        opacity={shown ? 0 : 1}
      >
        {children}
      </View>
      {shown ? (
        <View aria-hidden position="absolute">
          <FadeIn>
            <Spinner size="small" color="$accentText" />
          </FadeIn>
        </View>
      ) : null}
    </View>
  );
}
