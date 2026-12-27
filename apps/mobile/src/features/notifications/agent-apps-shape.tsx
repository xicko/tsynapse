import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';

import { PageColumn, pageEdge } from '@/components/page-column';

export function AgentAppsShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      <SkeletonText size="$4" lines={4} />
      <SkeletonGroup detail={false} end={48} />
    </PageColumn>
  );
}
