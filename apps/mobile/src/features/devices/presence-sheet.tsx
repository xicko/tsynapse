import type { Device, Presence } from '@tsynapse/api';
import { BottomSheet, ChoiceGroup, ErrorState, LoadingState } from '@tsynapse/ui';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useProblem } from '@/queries/use-problem';
import { useNow } from '@/time/use-now';

import { useDevices } from './devices-queries';
import { phonesOf, presenceSentence, stateNames, useCarry, usePresence } from './presence';

const sheetId = 'presence-sheet';
const automatic = '';

declare module 'react-native-actions-sheet' {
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
        hint="Automatic is the phone that last left or came home."
        error={error ? failureMessage(error) : undefined}
        onSelect={(value) => mutate(value)}
      />
      <Text fontSize="$2" color="$textMuted">
        The hub finds this out from the network of the phone, without its location. It keeps only
        what is true now, and no history.
      </Text>
    </>
  );
}

function Content() {
  const { data: presence, error, refetch } = usePresence();
  const { data: devices = [] } = useDevices();
  const problem = useProblem(error);
  if (presence) return <PresenceFacts presence={presence} devices={devices} />;
  return (
    <YStack height={200}>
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
