import type { Device, Presence } from '@tsynapse/api';
import { BottomSheet, ChoiceGroup, ErrorState, LoadingState, oneOff } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { Text } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useDevices } from './devices-queries';
import { phonesOf, presenceSentence, stateNames, useCarry, usePresence } from './presence';

const asTheAnswer = oneOff(200, 'about as high as the answer, so that nothing jumps');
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
        label="Which phone do you carry?"
        choices={[
          { value: automatic, label: 'Automatic' },
          ...phonesOf(devices).map(({ id, displayName }) => ({ value: id, label: displayName })),
        ]}
        selected={isPending ? variables : chosen}
        hint="Automatic: the phone that last left or came home"
        error={error ? failureMessage(error) : undefined}
        onSelect={(value) => mutate(value)}
      />
      <Text fontSize="$2" color="$textMuted">
        Found from the network of the phone. No location, no history.
      </Text>
    </>
  );
}

function Content() {
  const { data: devices = [] } = useDevices();
  return (
    <YStack height={asTheAnswer}>
      {problem ? (
        <ErrorState title="No answer" message={problem} onRetry={() => void refetch()} />
      ) : (
        <LoadingState message="Asking the hub…" />
      )}
    </YStack>
  );
}

export function PresenceSheet() {
  const { data: presence } = usePresence();
  return (
    <BottomSheet id={sheetId} title={presence ? stateNames[presence.state] : 'At home or away'}>
      <Content />
    </BottomSheet>
  );
}
