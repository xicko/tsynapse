import { EmptyState } from '@tsynapse/ui';

import { computerNeedsUpdate, hubNeedsUpdate } from '@/hub/needs-update';

type NeedsUpdateProps = { readonly computer?: string | undefined };

export function NeedsUpdate({ computer }: NeedsUpdateProps) {
  return <EmptyState {...(computer ? computerNeedsUpdate(computer) : hubNeedsUpdate)} />;
}
