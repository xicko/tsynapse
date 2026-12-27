import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';

import { appIconSize } from './app-icon';

export function NotificationsShape() {
  return <SkeletonGroup heading icon={appIconSize} detail={3} />;
}
