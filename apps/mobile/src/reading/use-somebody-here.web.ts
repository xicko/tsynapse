import { useEffect, useState } from 'react';

export const awayAfter = 2 * 60 * 1_000;

const signs = ['pointerdown', 'pointermove', 'wheel', 'keydown', 'focus'] as const;

export function useSomebodyHere(): boolean {
  const [isHere, setIsHere] = useState(false);
  useEffect(() => {
    let leaving: ReturnType<typeof setTimeout> | undefined;
    const leave = () => {
      clearTimeout(leaving);
      setIsHere(false);
    };
    const stay = () => {
      clearTimeout(leaving);
      leaving = setTimeout(leave, awayAfter);
      setIsHere(true);
    };
    for (const sign of signs) window.addEventListener(sign, stay, { passive: true });
    window.addEventListener('blur', leave);
    return () => {
      clearTimeout(leaving);
      for (const sign of signs) window.removeEventListener(sign, stay);
      window.removeEventListener('blur', leave);
    };
  }, []);
  return isHere;
}
