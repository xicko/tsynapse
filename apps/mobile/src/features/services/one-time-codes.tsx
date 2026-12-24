import { Group, Reveal, SwitchRow } from '@tsynapse/ui';
import { Text } from 'tamagui';
import { tsynapseNative, type PhoneRoot, type ServiceState } from 'tsynapse-native';

import { CopyRow } from '@/features/devices/copy-button';

import { rootIsOn, useCodesSwitch } from './root/use-root';
import { Hint } from './service-rows';

function Command({ packageName }: Pick<ServiceState, 'packageName'>) {
  const command = `adb shell cmd appops set ${packageName} RECEIVE_SENSITIVE_NOTIFICATIONS allow`;
  return (
    <>
      <Hint>
        Android hides messages with a one-time code from apps like this one, so the hub gets only
        their sender.
      </Hint>
      <Hint>Run this once on a computer that is connected over ADB:</Hint>
      <Text px="$4" fontSize="$2" select="text">
        {command}
      </Text>
      <Group>
        <CopyRow label="Copy command" text={command} />
      </Group>
    </>
  );
}

type CodesSwitchProps = { readonly root: PhoneRoot; readonly sends: boolean };

function CodesSwitch({ root, sends }: CodesSwitchProps) {
  const { ask, isPending, problem } = useCodesSwitch(root);
  return (
    <>
      <Group>
        <SwitchRow
          label="Send one-time codes"
          value={sends}
          saving={isPending}
          disabled={isPending}
          onChange={ask}
        />
      </Group>
      <Reveal open={problem !== undefined && !isPending} inGap="$2">
        <Hint>{problem}</Hint>
      </Reveal>
      <Hint>
        {sends
          ? 'Messages with a one-time code reach the hub and your other devices like every other one.'
          : 'Of a message with a one-time code the hub gets only the sender.'}
      </Hint>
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
      {hides ? <Command packageName={state.packageName} /> : null}
    </>
  );
}
