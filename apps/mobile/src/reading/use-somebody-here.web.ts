import { useEffect, useState } from 'react';

import { awayAfter, onSign } from './signs-of-somebody';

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
    const stopListening = onSign(stay);
    window.addEventListener('blur', leave);
    return () => {
      clearTimeout(leaving);
      stopListening();
      window.removeEventListener('blur', leave);
    };
  }, []);
  return isHere;
}
