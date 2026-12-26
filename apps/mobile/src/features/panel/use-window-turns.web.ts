import { useEffect, useEffectEvent } from 'react';

export function useWindowTurns(onShown: () => void, onLeft: () => void): void {
  const shown = useEffectEvent(onShown);
  const left = useEffectEvent(onLeft);
  useEffect(() => {
    let wasHere: boolean | undefined;
    const turn = (isHere: boolean) => {
      if (isHere === wasHere) return;
      wasHere = isHere;
      if (isHere) shown();
      else left();
    };
    const onFocus = () => turn(true);
    const onBlur = () => turn(false);
    const onVisibility = () => turn(document.visibilityState === 'visible');
    window.addEventListener('focus', onFocus);
    window.addEventListener('blur', onBlur);
    document.addEventListener('visibilitychange', onVisibility);
    return () => {
      window.removeEventListener('focus', onFocus);
      window.removeEventListener('blur', onBlur);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  }, []);
}
