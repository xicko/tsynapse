import type { RefObject } from 'react';
import type { TamaguiElement } from 'tamagui';

type PaneProps = { readonly ref?: RefObject<TamaguiElement | null> };

export function useArrowsInList(_enabled: boolean, _shown: string | undefined): PaneProps {
  return {};
}

export function rememberNeighbor(): () => boolean {
  return () => false;
}
