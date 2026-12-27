import { useUnfoldedStore } from '../text/unfolded-store';

import { useOpensAll } from './shown-work';

export function useStepOpen(id: string) {
  const opensAll = useOpensAll();
  const name = opensAll ? `closed ${id}` : id;
  const isTurned = useUnfoldedStore(({ unfolded }) => unfolded.has(name));
  const toggle = useUnfoldedStore((state) => state.toggle);
  return { open: isTurned !== opensAll, toggle: () => toggle(name) };
}
