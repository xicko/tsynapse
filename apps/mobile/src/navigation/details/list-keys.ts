import type { RefObject } from 'react';
import type { TamaguiElement } from 'tamagui';

type PaneProps = { readonly ref?: RefObject<TamaguiElement | null> };

export type PanesProps = { readonly list: PaneProps; readonly details: PaneProps };

const noKeys: PanesProps = { list: {}, details: {} };

export function useListKeys(
  _enabled: boolean,
  _shown: string | undefined,
  _leave: () => void,
): PanesProps {
  return noKeys;
}

export function rememberNeighbor(): () => boolean {
  return () => false;
}
