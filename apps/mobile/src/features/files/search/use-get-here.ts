import { t } from '@lingui/core/macro';
import type { FoundFile, Node } from '@tsynapse/api';
import { confirm, showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { formatBytes } from '../file-facts';
import { newId } from '../transfers/transfer';

import { nameOf } from './search-words';

const asksAbove = 1_000_000_000;

export function useGetHere({ id, displayName }: Pick<Node, 'id' | 'displayName'>) {
  const { api } = useHub();
  const ask = (path: string, key: string, largestBytes?: number) =>
    unwrap(
      api.POST('/file-requests', {
        params: { header: { 'Idempotency-Key': key } },
        body: { nodeId: id, path, ...(largestBytes ? { largestBytes } : {}) },
      }),
    );

  return async (file: FoundFile): Promise<void> => {
    const name = `“${nameOf(file)}”`;
    const key = newId('request');
    try {
      const { sent, sizeBytes, recipientId } = await ask(file.path, key, asksAbove);
      if (!sent) {
        const agrees = await confirm({
          title: t`Get ${name}?`,
          message: t`It has ${{ bytes: formatBytes(sizeBytes) }}.`,
          confirmLabel: t`Get it here`,
          icon: 'download',
          because: 'outside',
        });
        if (!agrees) return;
        await ask(file.path, key);
      }
      showToast({
        title: t`${displayName} sends ${name}`,
        message: recipientId
          ? t`It arrives here by itself.`
          : t`This device does not receive files by itself. It comes to Files and stays there for a week.`,
        tone: 'info',
      });
    } catch (error) {
      showFailure(t`Could not get ${name}`, error);
    }
  };
}
