import { useLocalSearchParams } from 'expo-router';
import { createContext, use, useEffect } from 'react';

import type { AddressPart, ShownAddress } from '@/components/keep-in-address';

export const activeSideMark = 'data-has-keyboard';

type TellName = (name: string) => void;
type WriteAddress = (wanted: AddressPart) => void;

export const SideAddressHere = createContext<ShownAddress | undefined>(undefined);
export const WriteAddressHere = createContext<WriteAddress | undefined>(undefined);
export const HasKeyboard = createContext(true);
export const TellSideName = createContext<TellName | undefined>(undefined);

export function useAddressHere(): ShownAddress {
  const ofPage = useLocalSearchParams();
  return use(SideAddressHere) ?? ofPage;
}

export const useIsInSide = () => use(SideAddressHere) !== undefined;

export function useTellSideName(name: string): boolean {
  const tell = use(TellSideName);
  useEffect(() => tell?.(name), [tell, name]);
  return tell !== undefined;
}
