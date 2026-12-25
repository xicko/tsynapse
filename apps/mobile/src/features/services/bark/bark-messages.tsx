import type { Bark } from '@tsynapse/api';
import { BellRing, Download, Unplug } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, Section, SwitchRow } from '@tsynapse/ui';
import { Linking } from 'react-native';
import { View, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { Hint } from '../service-rows';

import { BarkAddress } from './bark-address';
import { useBarkTest, useDisconnectBark, useMirrorToBark, useSaveBark } from './bark-queries';

const appStore = 'https://apps.apple.com/app/id1403753865';
const taken =
  'The Bark server took the message. If it does not appear within a minute, look whether iOS allows notifications of Bark.';

const words: Readonly<Record<Exclude<Bark['state'], 'off'>, string>> = {
  new: 'Nothing was sent since the hub started',
  works: 'The last message got through',
  fails: 'The last message did not get through',
  forgotten: 'It no longer knows this address. Paste the new one below.',
};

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

  return (
    <YStack gap="$5">
      {isOn ? (
        <Section label="Through Bark">
          <YStack gap="$2">
            <Group>
              <Row
                title="Send a test message"
                detail={isBroken ? undefined : `${server}. ${words[state]}`}
                problem={isBroken ? `${server}. ${words[state]}` : undefined}
                icon={BellRing}
                busy={test.isPending}
                trailing={null}
                onPress={() => test.mutate()}
              />
              <SwitchRow
                label="Copies from my other devices"
                hint="Everything that your phones and computers show, too. It can be a lot."
                value={mirror.isPending ? mirror.variables : mirrored}
                saving={mirror.isPending}
                onChange={(on) => mirror.mutate(on)}
              />
              <Row
                title="Disconnect"
                icon={Unplug}
                danger
                busy={disconnect.isPending}
                trailing={null}
                onPress={() => disconnect.mutate()}
              />
            </Group>
            <Reveal open={test.isSuccess || problem !== null}>
              <View role={problem ? 'alert' : 'status'}>
                <Hint>{problem ? failureMessage(problem) : taken}</Hint>
              </View>
            </Reveal>
          </YStack>
        </Section>
      ) : (
        <Section label="Messages on this device">
          <YStack gap="$2">
            <Group>
              <Row
                title="Get Bark"
                detail="A free app that shows the messages of your hub. Install it, open it once and allow its notifications."
                icon={Download}
                onPress={() => void Linking.openURL(appStore)}
              />
            </Group>
            <Hint>Then copy the address that Bark shows, and paste it here.</Hint>
          </YStack>
        </Section>
      )}
      {!isOn || isBroken ? (
        <BarkAddress busy={save.isPending} error={save.error} onSubmit={connect} />
      ) : null}
      <YStack gap="$2">
        <Hint>
          A message that you answer or read elsewhere leaves this device, too, but not always. iOS
          decides when, and Bark needs Background App Refresh for it.
        </Hint>
        <Hint>
          The Bark server and Apple can read the messages. The address is a secret, because whoever
          has it can send you messages.
        </Hint>
      </YStack>
    </YStack>
  );
}
