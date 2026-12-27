import { t } from '@lingui/core/macro';
import type { Device, Presence } from '@tsynapse/api';
import { BottomSheet, ChoiceGroup, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';

import { failureMessage } from '@/hub/failure';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useDevices } from './devices-queries';
import { chipOf } from './face-in-chip';
import { phonesOf, presenceSentence, stateNames, useCarry, usePresence } from './presence';

const sheetId = 'presence-sheet';
const automatic = '';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'presence-sheet': SheetDefinition;
  }
}

type FactsProps = { readonly presence: Presence; readonly devices: readonly Device[] };

function PresenceFacts({ presence, devices }: FactsProps) {
  const now = useNow();
  const { mutate, isPending, variables, error } = useCarry();
  const { deviceId, deviceChosen } = presence;
  const phone = devices.find(({ id }) => id === deviceId)?.displayName ?? deviceId;
  const chosen = deviceChosen ? deviceId : automatic;
  return (
    <>
      <Text fontSize="$3">{presenceSentence(presence, phone, now)}</Text>
      <ChoiceGroup
        label={t`Which phone do you carry?`}
        choices={[{ value: automatic, label: t`Automatic` }, ...phonesOf(devices).map(chipOf)]}
        selected={isPending ? variables : chosen}
        hint={t`Automatic: the phone that last left or came home`}
        error={error ? failureMessage(error) : undefined}
        onSelect={(value) => mutate(value)}
      />
      <Text
        fontSize="$2"
        color="$textMuted"
      >{t`Found from the network of the phone. No location, no history.`}</Text>
    </>
  );
}

function Content() {
  const query = useDevices();
  const { data: devices } = query;
  useTellMissing(query, t`devices`);
  return (
    <QueryView
      query={usePresence()}
      loading={t`Asking the hub…`}
      failed={t`Could not load where you are`}
      fits="content"
    >
      {(presence) => (devices ? <PresenceFacts presence={presence} devices={devices} /> : null)}
    </QueryView>
  );
}

export function PresenceSheet() {
  const { data: presence } = usePresence();
  return (
    <BottomSheet id={sheetId} title={presence ? stateNames[presence.state] : t`At home or away`}>
      <Content />
    </BottomSheet>
  );
}
