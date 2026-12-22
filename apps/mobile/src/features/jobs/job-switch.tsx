import type { Job } from '@tsynapse/api';
import { Button, View } from 'tamagui';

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
      opacity={saving ? 0.6 : 1}
      onPress={toggle}
    >
      <View
        width={52}
        height={28}
        rounded={14}
        p={2}
        borderWidth={1}
        borderColor="$color8"
        bg={enabled ? '$color12' : '$color4'}
        items={enabled ? 'flex-end' : 'flex-start'}
        justify="center"
      >
        <View width={22} height={22} rounded={11} bg={enabled ? '$color1' : '$color8'} />
      </View>
    </Button>
  );
}
