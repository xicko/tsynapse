import { useEffect, useEffectEvent } from 'react';

const asked = 'ask-update';

export function useAsksHere(canAsk: () => boolean): void {
  const asksHere = useEffectEvent(canAsk);
  useEffect(() => {
    const onAsked = (event: Event) => {
      if (asksHere()) event.preventDefault();
    };
    window.addEventListener(asked, onAsked);
    return () => window.removeEventListener(asked, onAsked);
  }, []);
}
