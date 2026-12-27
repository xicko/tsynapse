import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';

import { PageColumn } from '@/components/page-column';

export function SkillsShape() {
  return (
    <PageColumn kind="text" gap="$4">
      <Skeleton width="100%" height="$8" rounded="$4" />
      <SkeletonText size="$2" lines={3} />
      <SkeletonGroup detail={3} end={48} />
    </PageColumn>
  );
}
