import { RestsWhen } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import type { ReactNode } from 'react';

import { useAppVisible } from './use-app-visible';

export function RestsUnseen({ children }: { readonly children: ReactNode }) {
  const isVisible = useAppVisible();
  const isFocused = useIsFocused();
  return <RestsWhen resting={!isVisible || !isFocused}>{children}</RestsWhen>;
}
