import { t } from '@lingui/core/macro';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

export function useCopyOffers() {
  const query = useNodes();
  useTellMissing(query, t`computers`);
  return query.data?.filter(({ offersCopies, connected }) => offersCopies && connected);
}
