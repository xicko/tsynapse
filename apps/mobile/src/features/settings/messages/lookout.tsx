import { t } from '@lingui/core/macro';
import type { Lookout as Watch } from '@tsynapse/api';
import { ChoiceGroup, FieldNote, Group, Reveal, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { sentence } from '@/sentences/sentence';

import { useChangeLookout, useLookout, type LookoutChange } from './lookout-queries';

const byItself = '';

function hintOf({ enabled, watcher }: Watch): string {
  const name = enabled && watcher?.name;
  return name
    ? t`${name} may send messages to your phones while the hub is offline`
    : t`One computer of yours may send messages to your phones while the hub is offline`;
}

function noteOf({ enabled, refusal, problem }: Watch): string | undefined {
  const note = enabled ? problem : refusal;
  return note && sentence(note);
}

export function Lookout() {
  const { data } = useLookout();
  return (
    <Reveal open={data !== undefined} inGap="$5">
      {data ? <LookoutChoice known={data} /> : null}
    </Reveal>
  );
}

function LookoutChoice({ known }: { readonly known: Watch }) {
  const { mutate, isPending, variables } = useChangeLookout();
  const shown = isPending && variables ? withChange(known, variables) : known;
  return (
    <YStack gap="$3">
      <YStack gap="$2">
        <Group>
          <SwitchRow
            label={t`Watch the hub`}
            icon="hub"
            hint={hintOf(shown)}
            value={shown.enabled}
            saving={isPending}
            disabled={!shown.enabled && Boolean(shown.refusal)}
            onChange={(enabled) => mutate({ enabled })}
          />
        </Group>
        <FieldNote hint={isPending ? undefined : noteOf(shown)} />
      </YStack>
      <Reveal open={shown.enabled && !shown.refusal} inGap="$3">
        <ChoiceGroup
          label={t`Which computer watches`}
          choices={[
            { value: byItself, label: t`Chosen automatically` },
            ...shown.computers.map(({ deviceId, name }) => ({ value: deviceId, label: name })),
          ]}
          selected={shown.chosenId ?? byItself}
          onSelect={(chosenId) =>
            mutate(chosenId ? { enabled: true, chosenId } : { enabled: true })
          }
        />
      </Reveal>
    </YStack>
  );
}

function withChange({ refusal, computers }: Watch, change: LookoutChange): Watch {
  const watcher = computers.find(({ deviceId }) => deviceId === change.chosenId);
  return {
    computers,
    isWatched: false,
    ...change,
    ...(refusal ? { refusal } : {}),
    ...(watcher ? { watcher } : {}),
  };
}
