import { useState } from 'react';

import { useInUseFirst } from '@/features/devices/use-in-use-first';
import { useHub } from '@/hub/hub-session';

import { lastTarget } from './last-target';
import { useKnownRecipients, type FileTarget } from './use-recipients';

export const everyDevice = '';

export type ChosenTarget = {
  readonly targets: readonly FileTarget[];
  readonly target: FileTarget | undefined;
  readonly choice: string | undefined;
  readonly inUse: readonly string[];
  readonly firstIds: readonly string[];
  readonly choose: (targetId: string) => void;
};

export function useChosenTarget(wantedId: string | undefined): ChosenTarget {
  const { hubUrl } = useHub();
  const { targets: listed, complete, failed } = useKnownRecipients();
  const [last] = useState(() => lastTarget(hubUrl));
  const [firstId] = useState(() => wantedId ?? last?.recipient?.id);
  const [chosen, setChosen] = useState(() => firstId ?? (last && everyDevice));

  const kept = last?.recipient;
  const isListed = listed.some(({ id }) => id === kept?.id);
  const targets =
    kept && !complete && !isListed ? [{ ...kept, connected: true }, ...listed] : listed;
  const { inUse, inOrder } = useInUseFirst(targets, complete);
  const target = targets.find(({ id }) => id === chosen);
  const settled = complete || failed;
  const isKnown = target !== undefined || chosen === everyDevice || settled;
  return {
    targets: inOrder,
    target,
    choice: isKnown ? (target?.id ?? everyDevice) : undefined,
    inUse,
    firstIds: firstId === undefined ? inUse : [...inUse, firstId],
    choose: setChosen,
  };
}
