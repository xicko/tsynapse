import { useEffect, useRef } from 'react';
import type { DirectTarget, ShareTarget } from 'tsynapse-native';

import { lastTarget } from '@/features/files/last-target';
import type { Recipient } from '@/features/files/transfers/transfer';
import { useKnownRecipients } from '@/features/files/use-recipients';
import { useHub } from '@/hub/hub-session';

export function recipientOf({ id, name, isPhone }: DirectTarget): Recipient {
  return isPhone ? { id, name, way: 'hub' } : { id, name };
}

function lastFirst(targets: readonly DirectTarget[], lastId: string | undefined) {
  const last = targets.filter(({ id }) => id === lastId);
  return [...last, ...targets.filter(({ id }) => id !== lastId)];
}

type DirectTargetsProps = { readonly share: ShareTarget };

export function DirectTargets({ share }: DirectTargetsProps) {
  const { hubUrl } = useHub();
  const { targets, complete } = useKnownRecipients();
  const shown = useRef<string>(undefined);

  useEffect(() => {
    if (!complete) return;
    const wanted = targets.map(({ id, name, way }) => ({ id, name, isPhone: way === 'hub' }));
    const text = JSON.stringify(wanted);
    if (text === shown.current) return;
    shown.current = text;
    share.setTargets(lastFirst(wanted, lastTarget(hubUrl)?.recipient?.id)).catch(() => {
      shown.current = undefined;
    });
  }, [share, hubUrl, targets, complete]);

  return null;
}
