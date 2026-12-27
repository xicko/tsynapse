import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import { Switch } from '@tsynapse/ui/choices/switch';

import { useJobSwitch } from './jobs-queries';

export function JobSwitch({ job }: { readonly job: Job }) {
  const { name } = job;
  const { enabled, saving, toggle } = useJobSwitch(job);
  return <Switch label={t`${name} enabled`} value={enabled} busy={saving} onChange={toggle} />;
}
