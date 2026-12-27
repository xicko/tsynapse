import { t } from '@lingui/core/macro';
import type { Bark } from '@tsynapse/api';
import { confirm, Group, Reveal, Row, Section, Spoken, SwitchRow } from '@tsynapse/ui';
import { Linking } from 'react-native';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { Hint } from '../service-rows';

import { BarkAddress } from './bark-address';
import { useBarkTest, useDisconnectBark, useMirrorToBark, useSaveBark } from './bark-queries';

const appStore = 'https://apps.apple.com/app/id1403753865';
const taken = t`The Bark server took the message. If it does not appear within a minute, look whether iOS allows notifications of Bark.`;

const words: Readonly<Record<Exclude<Bark['state'], 'off'>, string>> = {
  new: t`Nothing was sent since the hub started`,
  works: t`The last message got through`,
  fails: t`The last message did not get through`,
  forgotten: t`It no longer knows this address. Paste the new one below.`,
};

function askToDisconnect(): Promise<boolean> {
  return confirm({
    title: t`Disconnect Bark?`,
    message: t`This device gets no more messages. To connect it again, copy the address in Bark.`,
    confirmLabel: t`Disconnect`,
    icon: 'disconnect',
    because: 'lost',
  });
}

export function BarkMessages({ bark }: { readonly bark: Bark }) {
  const test = useBarkTest();
  const save = useSaveBark();
  const mirror = useMirrorToBark();
  const disconnect = useDisconnectBark();
  const { state, server = 'Bark', mirrored } = bark;
  const isOn = state !== 'off';
  const isBroken = state === 'forgotten' || state === 'fails';
  const problem = test.error ?? mirror.error ?? disconnect.error;

  const connect = (address: string) => {
    test.reset();
    save.mutate(address, { onSuccess: () => test.mutate() });
  };
  const askAndDisconnect = async () => {
    if (await askToDisconnect()) disconnect.mutate();
  };

  return (
    <YStack gap="$5">
      {isOn ? (
        <Section label={t`Through Bark`}>
          <YStack gap="$2">
            <Group>
              <Row
                title={t`Send a test`}
                detail={isBroken ? undefined : `${server}. ${words[state]}`}
                problem={isBroken ? `${server}. ${words[state]}` : undefined}
                icon="send"
                busy={test.isPending}
                trailing={null}
                onPress={() => test.mutate()}
              />
              <SwitchRow
                label={t`Copies from others`}
                icon="devices"
                hint={t`It can be a lot.`}
                value={mirror.isPending ? mirror.variables : mirrored}
                saving={mirror.isPending}
                onChange={(on) => mirror.mutate(on)}
              />
              <Row
                title={t`Disconnect`}
                icon="disconnect"
                danger
                busy={disconnect.isPending}
                trailing={null}
                onPress={() => void askAndDisconnect()}
              />
            </Group>
            <Reveal open={test.isSuccess || problem !== null} inGap="$2">
              <Spoken role={problem ? 'alert' : 'status'}>
                <Hint>{problem ? failureMessage(problem) : taken}</Hint>
              </Spoken>
            </Reveal>
          </YStack>
        </Section>
      ) : (
        <Section label={t`Messages on this device`}>
          <YStack gap="$2">
            <Group>
              <Row
                title={t`Get Bark`}
                detail={t`Open it once, allow its notifications`}
                icon="download"
                onPress={() => void Linking.openURL(appStore)}
              />
            </Group>
            <Hint>{t`Copy the address in Bark and paste it here.`}</Hint>
          </YStack>
        </Section>
      )}
      {!isOn || isBroken ? (
        <BarkAddress busy={save.isPending} error={save.error} onSubmit={connect} />
      ) : null}
      <YStack gap="$2">
        <Hint>{t`What you read elsewhere leaves this device late or never.`}</Hint>
        <Hint>{t`Bark and Apple can read messages. Keep the address secret.`}</Hint>
      </YStack>
    </YStack>
  );
}
