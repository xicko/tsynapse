import { useEffect, useState } from 'react';
import { AppState } from 'react-native';

export function useCameToFront(): number {
  const [cameAt, setCameAt] = useState(Date.now);
  useEffect(() => {
    let wasAway = AppState.currentState === 'background';
    const subscription = AppState.addEventListener('change', (state) => {
      if (state === 'background') wasAway = true;
      if (state !== 'active' || !wasAway) return;
      wasAway = false;
      setCameAt(Date.now());
    });
    return () => subscription.remove();
  }, []);
  return cameAt;
}
