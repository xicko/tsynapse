import { t } from '@lingui/core/macro';
import { confirm, showToast } from '@tsynapse/ui';

import { showFailure } from '@/hub/show-failure';

import { secretKindOf, useSendClip, type SecretKind } from './clip-queries';
import { nameOfSecret } from './secret-names';

const mostBytes = 100 * 1024;

const askAbout = (kind: SecretKind) =>
  confirm({
    title: t`This looks like ${{ secret: nameOfSecret(kind) }}`,
    message: t`It was not shared. You can send this one: it is hidden in the list, and the hub forgets it after 10 minutes.`,
    confirmLabel: t`Send this one`,
    icon: 'send',
    because: 'access',
  });

export function useShareText() {
  const { mutateAsync, isPending } = useSendClip();

  const send = async (text: string, sensitive: boolean): Promise<boolean> => {
    try {
      await mutateAsync({ text, sensitive });
      return true;
    } catch (error) {
      const kind = secretKindOf(error);
      if (!kind) {
        showFailure(t`Not shared`, error);
        return false;
      }
      return (await askAbout(kind)) && send(text, true);
    }
  };

  const share = async (text: string): Promise<boolean> => {
    if (!text.trim()) return false;
    if (new TextEncoder().encode(text).length > mostBytes) {
      showToast({
        title: t`Too long to share`,
        message: t`A text has at most 100 KB. Send it as a file.`,
        tone: 'error',
      });
      return false;
    }
    return send(text, false);
  };

  return { share, isPending };
}
