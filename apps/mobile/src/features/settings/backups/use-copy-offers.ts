import { useNodes } from '@/features/nodes/nodes-queries';

export function useCopyOffers() {
  const { data: nodes = [] } = useNodes();
  return nodes.filter(({ offersCopies, connected }) => offersCopies && connected);
}
