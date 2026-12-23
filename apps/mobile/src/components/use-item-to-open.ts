import { router, useLocalSearchParams } from 'expo-router';
import { useEffect, useEffectEvent } from 'react';

export function useItemToOpen(show: (itemId: string) => void): void {
  const { open: itemId } = useLocalSearchParams<{ open?: string }>();
  const showItem = useEffectEvent((wanted: string) => {
    router.setParams({ open: undefined });
    show(wanted);
  });

  useEffect(() => {
    if (!itemId) return undefined;
    const afterFirstRender = setTimeout(() => showItem(itemId));
    return () => clearTimeout(afterFirstRender);
  }, [itemId]);
}
