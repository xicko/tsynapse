import { useState } from 'react';

import { useAddressHere } from '@/navigation/details/side';

import { textIn, useKeepInAddress } from './keep-in-address';

export function useTabInAddress<Name extends string>(
  names: readonly [Name, ...Name[]],
  whenUnnamed: (before: string | undefined) => Name | undefined = () => undefined,
  part = 'tab',
) {
  const asked = textIn(useAddressHere(), part);
  const [state, setState] = useState(() => ({ asked, wanted: asked ?? whenUnnamed(undefined) }));
  if (state.asked !== asked) setState({ asked, wanted: asked ?? whenUnnamed(state.wanted) });
  const [first] = names;
  const tab = names.find((name) => name === state.wanted) ?? first;
  useKeepInAddress({ [part]: tab === first ? undefined : tab });
  const choose = (wanted: Name) => setState((before) => ({ ...before, wanted }));
  return [tab, choose] as const;
}
