import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';

import { PageColumn } from '@/components/page-column';

const cards = [0, 1, 2, 3];

export function TodosShape() {
  return (
    <PageColumn kind="text" pt="$4" gap="$3">
      <SkeletonHeading />
      {cards.map((card) => (
        <SkeletonCard key={card} lines={['$3', '$2']} buttons={3} />
      ))}
    </PageColumn>
  );
}
