import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';

import { useLate } from '@/time/use-late';

const usuallySent = 1_000;

export function useIsSlow(isPending: boolean): boolean {
  return useLate(isPending, isPending ? usuallySent : 0);
}

export function SendingLine() {
  return (
    <Text role="status" fontSize="$2" color="$textMuted" numberOfLines={1}>
      {t`Sending…`}
    </Text>
  );
}
