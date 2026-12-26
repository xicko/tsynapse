import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';

import { textIn, useKeepInAddress } from './keep-in-address';

export function useTabInAddress<Name extends string>(
  names: readonly [Name, ...Name[]],
  besideDetails: readonly Name[] = [],
) {
  const asked = textIn(useLocalSearchParams(), 'tab');
  const [state, setState] = useState({ asked, wanted: asked });
  if (state.asked !== asked) {
    const stays = besideDetails.some((name) => name === state.wanted);
    setState({ asked, wanted: asked ?? (stays ? state.wanted : undefined) });
  }
  const [first] = names;
  const tab = names.find((name) => name === state.wanted) ?? first;
  useKeepInAddress({ tab: tab === first ? undefined : tab });
  const choose = (wanted: Name) => setState((before) => ({ ...before, wanted }));
  return [tab, choose] as const;
}
