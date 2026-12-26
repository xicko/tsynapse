import { useEffect, useEffectEvent } from 'react';

export function useWindowTurns(onShown: () => void, onLeft: () => void): void {
  const shown = useEffectEvent(onShown);
  const left = useEffectEvent(onLeft);
  useEffect(() => {
    const onFocus = () => shown();
    const onBlur = () => left();
    window.addEventListener('focus', onFocus);
    window.addEventListener('blur', onBlur);
    return () => {
      window.removeEventListener('focus', onFocus);
      window.removeEventListener('blur', onBlur);
    };
  }, []);
}
