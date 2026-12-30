import { t } from '@lingui/core/macro';
import { useQuery } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';
import type { PhoneClipboard } from 'tsynapse-native';

import { PageIsShown } from '@/events/shown-age';
import { useRootRequest } from '@/features/services/root/use-root';
import { serviceStateKey } from '@/features/services/service-state';
import { problemOf } from '@/features/services/wireless-adb/root-results';

const sayWhoReads = (sends: boolean) => {
  if (!sends) return;
  showToast({
    title: t`Copying is enough now`,
    message: t`Android and your root app show a short message each time.`,
  });
};

export function useSendCopies(clipboard: PhoneClipboard) {
  const { data: sends } = useQuery({
    queryKey: [...serviceStateKey, 'sends-copies'],
    queryFn: () => clipboard.sendsCopies(),
    initialData: clipboard.sendsCopies,
    networkMode: 'always',
    enabled: use(PageIsShown),
    staleTime: 0,
    refetchOnWindowFocus: 'always',
  });
  const { ask, isPending, result } = useRootRequest<boolean>(
    'root-copies',
    clipboard.sendCopies,
    sayWhoReads,
  );
  return { sends, ask, isPending, problem: isPending || !result ? undefined : problemOf(result) };
}
