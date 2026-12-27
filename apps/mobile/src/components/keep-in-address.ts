import { NavigationContext } from 'expo-router/react-navigation';
import { use, useEffect, useEffectEvent } from 'react';

import { useAddressHere, WriteAddressHere } from '@/navigation/details/side';

export type AddressPart = Readonly<Record<string, string | undefined>>;
export type ShownAddress = Readonly<Record<string, string | readonly string[] | undefined>>;

export function textIn(shown: ShownAddress, name: string): string | undefined {
  const value = shown[name];
  return typeof value === 'string' ? value : undefined;
}

export function useKeepInAddress(wanted: AddressPart): void {
  const route = use(NavigationContext);
  const writeHere = use(WriteAddressHere);
  const shown = useAddressHere();
  const differs = Object.entries(wanted).some(([name, value]) => shown[name] !== value);
  const version = JSON.stringify(wanted);
  const write = useEffectEvent(() => (writeHere ? writeHere(wanted) : route?.setParams(wanted)));

  useEffect(() => {
    if (!differs) return undefined;
    const afterRender = setTimeout(write);
    return () => clearTimeout(afterRender);
  }, [differs, version]);
}
