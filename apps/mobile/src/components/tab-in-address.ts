import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';

import { textIn, useKeepInAddress } from './keep-in-address';

export function useTabInAddress<Name extends string>(
  names: readonly [Name, ...Name[]],
  whenUnnamed: (before: string | undefined) => Name | undefined = () => undefined,
) {
  const asked = textIn(useLocalSearchParams(), 'tab');
  const [state, setState] = useState(() => ({ asked, wanted: asked ?? whenUnnamed(undefined) }));
  if (state.asked !== asked) setState({ asked, wanted: asked ?? whenUnnamed(state.wanted) });
  const [first] = names;
  const tab = names.find((name) => name === state.wanted) ?? first;
  useKeepInAddress({ tab: tab === first ? undefined : tab });
  const choose = (wanted: Name) => setState((before) => ({ ...before, wanted }));
  return [tab, choose] as const;
}
