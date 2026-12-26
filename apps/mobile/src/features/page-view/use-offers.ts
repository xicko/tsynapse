import { useRef, useState } from 'react';

import { offeredBy } from './offered';

const period = 10_000;
const mostInPeriod = 20;

export function useOffers(onOffered: (text: string) => void) {
  const heard = useRef<readonly number[]>([]);
  const [isNoisy, setNoisy] = useState(false);

  const hear = (said: unknown) => {
    const now = Date.now();
    heard.current = [...heard.current.filter((at) => now - at < period), now];
    if (heard.current.length > mostInPeriod) {
      setNoisy(true);
      return;
    }
    const text = offeredBy(said);
    if (text !== undefined) onOffered(text);
  };
  const listenAgain = () => {
    heard.current = [];
    setNoisy(false);
  };
  return { hear, isNoisy, listenAgain };
}
