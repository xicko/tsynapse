import { useEffect, useState } from 'react';

import { canDivide } from '@/navigation/split/can-divide';

import { savedTabs, saveTabs, tabsWith } from './tabs';

type TabsOptions = {
  readonly shown: readonly string[];
  readonly isThere: (terminalId: string) => boolean;
};

export function useTabs({ shown, isThere }: TabsOptions) {
  const [known, setKnown] = useState(savedTabs);
  const tabs = canDivide ? tabsWith(known, shown, isThere) : known;
  if (tabs !== known) setKnown(tabs);
  useEffect(() => {
    if (canDivide) saveTabs(tabs);
  }, [tabs]);
  const close = (terminalId: string) =>
    setKnown((current) => current.filter((id) => id !== terminalId));
  return { ids: tabs, close };
}
