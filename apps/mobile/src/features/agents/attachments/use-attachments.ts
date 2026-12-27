import { t } from '@lingui/core/macro';
import { useEffect } from 'react';

import { useHub } from '@/hub/hub-session';

import type { Attached, Progress } from './attachment';
import { useAttachmentStore } from './attachment-store';
import { hasCopy } from './on-device/copies';
import type { Picked } from './on-device/types';
import {
  attach,
  detach,
  forgetSent,
  placeOf,
  replaceAll,
  reset,
  tidyUp,
  uploadAgain,
  uploadAll,
  type Place,
} from './uploads';

export type Shown = Attached & { readonly progress: Progress | undefined };

const none: readonly Attached[] = [];
const interrupted = {
  name: 'failed',
  problem: t`The upload was interrupted.`,
  again: true,
} as const;
const lost = {
  name: 'failed',
  problem: t`It is no longer here. Add it again.`,
  again: false,
} as const;

function progressOf({ id, key }: Attached, doing: Progress | undefined): Progress | undefined {
  if (doing || id) return doing;
  return hasCopy(key) ? interrupted : lost;
}

export function usePlace(name: string, initial?: readonly Attached[]): Place {
  return placeOf(useHub(), name, initial);
}

export function useAttachments(name: string, initial = none) {
  const place = usePlace(name, initial);
  const attached = useAttachmentStore(({ byDraft }) => byDraft[place.draft]) ?? initial;
  const doing = useAttachmentStore((state) => state.doing);
  useEffect(tidyUp, []);
  const shown = attached.map((item): Shown => ({
    ...item,
    progress: progressOf(item, doing[item.key]),
  }));
  const ids = attached.flatMap(({ id }) => id ?? []);
  return {
    shown,
    ids,
    isEmpty: attached.length === 0,
    isUploaded: ids.length === attached.length,
    add: (picked: readonly Picked[]) => attach(place, picked),
    remove: (key: string) => detach(place, key),
    tryAgain: (key: string) => uploadAgain(place, key),
    forgetSent: (sent: readonly string[]) => forgetSent(place, sent),
    reset: () => reset(place),
    replace: (items: readonly Attached[]) => replaceAll(place, items),
    uploadAll: () => uploadAll(place),
  };
}
