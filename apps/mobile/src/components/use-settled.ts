import { useEffect, useState } from 'react';

const untilTypingPauses = 300;

export function useSettled(text: string, pause = untilTypingPauses): string {
  const [settled, setSettled] = useState(text);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(text), pause);
    return () => clearTimeout(timer);
  }, [text, pause]);
  return text.trim() === '' ? '' : settled;
}
