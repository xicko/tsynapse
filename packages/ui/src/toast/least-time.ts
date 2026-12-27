import { useEffect } from 'react';
import { AccessibilityInfo, AppState } from 'react-native';

let least = 0;

export const leastTime = () => least;

async function read(): Promise<void> {
  least = await AccessibilityInfo.getRecommendedTimeoutMillis(0);
}

export function useLeastTime(): void {
  useEffect(() => {
    void read();
    const coming = AppState.addEventListener('change', (state) => {
      if (state === 'active') void read();
    });
    return () => coming.remove();
  }, []);
}
