import { QuietButton, scale, useQuietSizes } from '@tsynapse/ui';
import type { AgentEvent } from '@tsynapse/api';
import { View } from 'tamagui';

import { rewindTo } from './rewind-action';
import { useRewindTo } from './rewinds';

export function RewindButton({ event }: { readonly event: AgentEvent }) {
  const rewind = useRewindTo(event);
  const { around } = useQuietSizes();
  if (!rewind) return null;
  const { words, label, icon, disabled = false, run } = rewindTo(rewind);
  return (
    <View mt={scale.space[1] - around} mb={-around}>
      <QuietButton
        icon={icon}
        aria-label={label ?? words}
        aria-haspopup="dialog"
        disabled={disabled}
        onPress={run}
      >
        {words}
      </QuietButton>
    </View>
  );
}
