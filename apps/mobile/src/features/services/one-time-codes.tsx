import { t } from '@lingui/core/macro';
import { codeStyle, Group, Reveal, Spoken, SwitchRow, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative, type PhoneRoot, type ServiceState } from 'tsynapse-native';

import { CopyRow } from '@/components/copy-button';

import { rootIsOn, useCodesSwitch } from './root/use-root';
import { Hint, StatusRow } from './service-rows';

function HiddenCodes({ packageName }: Pick<ServiceState, 'packageName'>) {
  const [showsCommand, setShowsCommand] = useState(false);
  const command = `adb shell cmd appops set ${packageName} RECEIVE_SENSITIVE_NOTIFICATIONS allow`;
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
          <Hint>{t`Run this once on a computer that is connected over ADB:`}</Hint>
          <Text px="$4" fontSize="$2" select="text" style={codeStyle}>
            {command}
          </Text>
          <Group>
            <CopyRow label={t`Copy command`} text={command} />
          </Group>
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
      {hides ? <HiddenCodes packageName={state.packageName} /> : null}
    </>
  );
}
