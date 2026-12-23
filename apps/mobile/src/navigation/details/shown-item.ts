import { router, useLocalSearchParams } from 'expo-router';

import { useHasDetails } from '../layout-store';

export type ShownItem = {
  readonly shown: string | undefined;
  readonly isShown: (itemId: string) => boolean | undefined;
};

export const showItem = (itemId: string | undefined) => router.setParams({ show: itemId });

export function useShownItem(): ShownItem {
  const { show } = useLocalSearchParams<{ show?: string }>();
  const hasDetails = useHasDetails();
  const shown = hasDetails && show ? show : undefined;
  return { shown, isShown: (itemId) => (hasDetails ? itemId === shown : undefined) };
}
