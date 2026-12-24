import { useEffect, useEffectEvent, useState } from 'react';
import { useReducedMotion } from 'react-native-reanimated';

const quickPace = 32;
const calmPace = 96;
const longText = 8_000;
const catchUpTime = 240;
const lastCatchUpTime = 120;
const longestWord = 24;

type Revealing = {
  readonly text: string;
  readonly shown: number;
  readonly pace: number;
  readonly isOver: boolean;
};

function endOfWord(text: string, wanted: number): number {
  for (let at = wanted; at < Math.min(text.length, wanted + longestWord); at += 1) {
    if (/\s/.test(text.charAt(at))) return at;
  }
  const code = text.charCodeAt(wanted);
  return code >= 0xdc00 && code <= 0xdfff ? wanted + 1 : wanted;
}

export function revealMore({ text, shown, pace, isOver }: Revealing): number {
  const behind = text.length - shown;
  if (behind <= 0) return shown;
  const step = Math.ceil((behind * pace) / (isOver ? lastCatchUpTime : catchUpTime));
  const wanted = shown + Math.max(1, step);
  return wanted >= text.length ? text.length : endOfWord(text, wanted);
}

export function useRevealed(text: string, isOver: boolean) {
  const isStill = useReducedMotion();
  const [shown, setShown] = useState(text.length);
  const isBehind = !isStill && shown < text.length;
  const pace = text.length > longText ? calmPace : quickPace;
  const goOn = useEffectEvent(() =>
    setShown((before) => revealMore({ text, shown: before, pace, isOver })),
  );

  useEffect(() => {
    if (!isBehind) return undefined;
    const timer = setInterval(goOn, pace);
    return () => clearInterval(timer);
  }, [isBehind, pace]);

  return { shown: isBehind ? text.slice(0, shown) : text, isBehind };
}
