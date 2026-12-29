import { t } from '@lingui/core/macro';
import { Undo2 } from '@tamagui/lucide-icons';
import type { AgentEvent } from '@tsynapse/api';
import { IconButton } from '@tsynapse/ui';
import { View } from 'tamagui';

import { openSheet } from '@/sheets/open-sheet';

import { useRewindTo } from './rewinds';

export function RewindButton({ event }: { readonly event: AgentEvent }) {
  const rewind = useRewindTo(event);
  if (!rewind) return null;
  const { sessionId, mayGoBack } = rewind;
  return (
    <View my="$-2" mr="$-2">
      <IconButton
        label={t`Rewind to here`}
        icon={Undo2}
        iconSize="$icon.standard"
        iconColor="$textMuted"
        aria-haspopup="dialog"
        disabled={!mayGoBack}
        onPress={() => void openSheet('rewind-sheet', { sessionId, message: event })}
      />
    </View>
  );
}
