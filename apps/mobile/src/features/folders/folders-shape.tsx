import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';

import { PageColumn, pageEdge } from '@/components/page-column';

export function FoldersShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$4">
      <SkeletonCard lines={['$3', '$2', '$2', '$2', '$2', '$2']} />
      <SkeletonCard lines={['$5', '$2', '$3', '$2', '$2', '$3', '$2', '$2']} buttons={2} />
      <SkeletonCard lines={['$5', '$2', '$3', '$2', '$2', '$3', '$2', '$2']} buttons={2} />
    </PageColumn>
  );
}
