import { t } from '@lingui/core/macro';
import { Group, Reveal, Spoken, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative, type PhoneRoot, type ServiceState } from 'tsynapse-native';

import { CodesCommand } from './codes-command';
import { rootIsOn, useCodesSwitch } from './root/use-root';
import { Hint, StatusRow } from './service-rows';

type HiddenCodesProps = Pick<ServiceState, 'packageName' | 'missesOneTimeCodes'>;

function HiddenCodes({ packageName, missesOneTimeCodes }: HiddenCodesProps) {
  const [showsCommand, setShowsCommand] = useState(missesOneTimeCodes);
  return (
    <YStack gap="$2">
      <Group>
        <StatusRow
          label={t`One-time codes`}
          icon="codes"
          on={false}
          expanded={showsCommand}
          onPress={() => setShowsCommand(!showsCommand)}
        >
          {t`Hidden`}
        </StatusRow>
      </Group>
      <Reveal open={showsCommand} inGap="$2">
        <YStack gap="$2">
          <Hint>{t`Android hides one-time codes. The hub gets only the sender.`}</Hint>
          <CodesCommand packageName={packageName} />
        </YStack>
      </Reveal>
    </YStack>
  );
}

type CodesSwitchProps = { readonly root: PhoneRoot; readonly sends: boolean };

function CodesSwitch({ root, sends }: CodesSwitchProps) {
  const { ask, isPending, problem } = useCodesSwitch(root);
  return (
    <>
      <Group>
        <SwitchRow
          label={t`Send one-time codes`}
          icon="codes"
          value={sends}
          saving={isPending}
          disabled={isPending}
          onChange={ask}
        />
      </Group>
      <Reveal open={problem !== undefined && !isPending} inGap="$2">
        <Spoken role="alert">
          <Hint>{problem}</Hint>
        </Spoken>
      </Reveal>
    </>
  );
}

export function OneTimeCodes({ state }: { readonly state: ServiceState }) {
  const sends = rootIsOn(state.root) ? (state.root?.sendsCodes ?? null) : null;
  const hides = state.oneTimeCodesHidden && sends !== false;
  return (
    <>
      {tsynapseNative.root && sends !== null ? (
        <CodesSwitch root={tsynapseNative.root} sends={sends} />
      ) : null}
      {hides ? <HiddenCodes {...state} /> : null}
    </>
  );
}
