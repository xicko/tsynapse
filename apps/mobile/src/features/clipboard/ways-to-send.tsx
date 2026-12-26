import { useEffect } from 'react';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

import { useSettings } from '@/features/settings/settings-queries';

function Offer({ clipboard }: { readonly clipboard: PhoneClipboard }) {
  const isShared = useSettings().settings?.clipboardShared;

  useEffect(() => {
    if (isShared !== undefined) clipboard.offer(isShared);
  }, [clipboard, isShared]);

  return null;
}

export function WaysToSend() {
  const { clipboard } = tsynapseNative;
  return clipboard ? <Offer clipboard={clipboard} /> : null;
}
