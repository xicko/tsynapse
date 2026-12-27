import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

export function useCopyOffers() {
  const query = useNodes();
  useTellMissing(query, 'computers');
  return query.data?.filter(({ offersCopies, connected }) => offersCopies && connected);
}
