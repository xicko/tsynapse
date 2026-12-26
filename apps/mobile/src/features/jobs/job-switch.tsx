import type { Job } from '@tsynapse/api';
import { faded, ToggleTrack } from '@tsynapse/ui';
import { Button } from 'tamagui';

import { useJobSwitch } from './jobs-queries';

export function JobSwitch({ job }: { readonly job: Job }) {
  const { enabled, saving, toggle } = useJobSwitch(job);
  return (
    <Button
      chromeless
      role="switch"
      aria-label={`${job.name} enabled`}
      aria-checked={enabled}
      aria-busy={saving}
      width={56}
      height={44}
      p={0}
      opacity={saving ? faded.waiting : 1}
      onPress={toggle}
    >
      <ToggleTrack on={enabled} />
    </Button>
  );
}
