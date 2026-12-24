import { useUnfoldedStore } from './unfolded-store';

const mostShares = 100;

function sharesTaken(unfolded: ReadonlySet<string>, id: string): number {
  let shares = 1;
  while (shares < mostShares && unfolded.has(`${id}+${shares.toString()}`)) shares += 1;
  return shares;
}

export function useShare(id: string) {
  const shares = useUnfoldedStore((state) => sharesTaken(state.unfolded, id));
  const toggle = useUnfoldedStore((state) => state.toggle);
  return { shares, takeMore: () => toggle(`${id}+${shares.toString()}`) };
}
