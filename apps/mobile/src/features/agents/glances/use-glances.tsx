import type { AgentSession } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { usePlannedGlance } from '@/features/later/planned-prompts';
import { usePhoneGlance } from '@/features/test-phones/phone-in-use';

import { useChangesGlance } from '../changes/changes-glance';
import { useSwitchedGlance } from '../overload/switched-glance';
import { useQueuedGlance } from '../queue/queued-messages';
import { useLaterGlance } from '../sessions/later-messages';
import { useWaitingGlance } from '../sessions/waiting-messages';
import { useSitesGlance } from '../sites/running-sites';

import type { Glance } from './glance';
import { GlanceLine } from './glance-line';

type GlancesOptions = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly away: boolean;
};

export function useGlances({ session, computer, away }: GlancesOptions) {
  const [wanted, setWanted] = useState<Glance['name']>();
  const sites = useSitesGlance({ session, computer });
  const phone = usePhoneGlance(session);
  const later = useLaterGlance(session.id);
  const waiting = useWaitingGlance({ session, computer });
  const queued = useQueuedGlance({ session, computer, away });
  const planned = usePlannedGlance(session);
  const changes = useChangesGlance(session);
  const switched = useSwitchedGlance(session);

  const glances = [later, waiting, queued, planned, switched, phone, sites, changes].filter(
    (one) => one !== undefined,
  );
  const open = glances.find(({ name }) => name === wanted);
  if (wanted && !open) setWanted(undefined);

  return {
    line:
      glances.length > 0 ? (
        <GlanceLine glances={glances} open={open?.name} onOpen={setWanted} />
      ) : undefined,
    opened: (
      <Reveal open={open !== undefined} follows inGap="$2">
        <YStack key={open?.name}>{open && 'opened' in open ? open.opened : null}</YStack>
      </Reveal>
    ),
  };
}
