import { t } from '@lingui/core/macro';
import { Columns2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { useFitsTwo } from '@/navigation/details/use-list-width';
import { useHasDetails } from '@/navigation/layout-store';
import { canDivide } from '@/navigation/split/can-divide';

import { openBeside } from './shown-sides';

export function useBesideItem(sessionId: string | undefined, isShown = false): readonly MenuItem[] {
  const blocked = useFitsTwo() ? undefined : t`There is no space for another one`;
  const isOffered = useHasDetails() && canDivide && !isShown;
  if (!isOffered || sessionId === undefined) return [];
  const run = () => openBeside(sessionId);
  return [{ name: 'beside', label: t`Open beside`, icon: Columns2, blocked, run }];
}
