import { t } from '@lingui/core/macro';
import { Badge } from '@tsynapse/ui';

import { inUseNow } from './device-facts';

type OnlineBadgeProps = { readonly online: boolean; readonly isInUse?: boolean };

export function OnlineBadge({ online, isInUse = false }: OnlineBadgeProps) {
  if (!online) return <Badge>{t`Offline`}</Badge>;
  return <Badge tone="success">{isInUse ? inUseNow : t`Online`}</Badge>;
}
