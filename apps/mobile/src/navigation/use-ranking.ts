import { useEffect } from 'react';
import { AppState } from 'react-native';

import { useTabOrderStore } from './tab-order-store';

const awayFor = 15 * 60 * 1_000;

export function useRanking(): void {
  useEffect(() => {
    let leftAt: number | undefined;
    const watch = AppState.addEventListener('change', (state) => {
      if (state !== 'active') {
        leftAt ??= Date.now();
        return;
      }
      if (leftAt !== undefined && Date.now() - leftAt >= awayFor) {
        useTabOrderStore.getState().rankAgain(Date.now());
      }
      leftAt = undefined;
    });
    return () => watch.remove();
  }, []);
}
