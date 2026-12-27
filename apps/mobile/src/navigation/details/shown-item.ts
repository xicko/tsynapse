import { router } from 'expo-router';

import { useHasDetails } from '../layout-store';

import { useAddressHere, useIsInSide } from './side';

export type ShownAs =
  | 'show'
  | 'request'
  | 'changes'
  | 'helper'
  | 'page'
  | 'project'
  | 'pull'
  | 'pulls'
  | 'terminal'
  | 'rule'
  | 'conversation';

export type ShownItem = {
  readonly shown: string | undefined;
  readonly isShown: (itemId: string) => boolean | undefined;
};

export const showItem = (itemId: string | undefined) => router.setParams({ show: itemId });

export const showNothing = () =>
  router.setParams({
    show: undefined,
    request: undefined,
    changes: undefined,
    helper: undefined,
    page: undefined,
    project: undefined,
    pull: undefined,
    pulls: undefined,
    terminal: undefined,
    rule: undefined,
    conversation: undefined,
  });

export function useShownItem(as: ShownAs = 'show'): ShownItem {
  const itemId = useAddressHere()[as];
  const isWide = useHasDetails();
  const hasDetails = useIsInSide() || isWide;
  const shown = hasDetails && typeof itemId === 'string' && itemId ? itemId : undefined;
  return { shown, isShown: (other) => (hasDetails ? other === shown : undefined) };
}
