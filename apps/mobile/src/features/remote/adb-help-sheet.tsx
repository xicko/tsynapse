import type { Device } from '@tsynapse/api';
import { BottomSheet, Section, SheetButton, SheetButtons } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { CopyButton } from '@/features/devices/copy-button';
import { adbPortOf, mainAddress } from '@/features/devices/device-facts';
import { useDevice } from '@/features/devices/devices-queries';

const sheetId = 'adb-help-sheet';
const usualPort = 5555;

export type HelpTopic = 'closed' | 'silent' | 'pair';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'adb-help-sheet': SheetDefinition<{
      payload: { readonly deviceId: string; readonly topic: HelpTopic };
      returnValue: 'done' | undefined;
    }>;
  }
}

type Way = {
  readonly title: string;
  readonly steps: readonly string[];
  readonly command?: string;
};

const titles = {
  closed: 'Open ADB again',
  silent: 'Let ADB through again',
  pair: 'Pair this phone',
} as const;

function waysOf(topic: HelpTopic, device: Device): readonly Way[] {
  const { displayName: phone } = device;
  const port = adbPortOf(device) ?? usualPort;
  const inTheApp = [
    `Open tsynapse on ${phone}.`,
    'Go to Settings, then Background Services, then Wireless ADB.',
  ];
  const overCable: Way = {
    title: 'Without root',
    steps: [
      `Connect ${phone} with a USB cable to a computer that has adb.`,
      'Run this command there. The port stays open until the phone restarts.',
    ],
    command: `adb tcpip ${port}`,
  };
  switch (topic) {
    case 'closed':
      return [
        {
          title: 'With root',
          steps: [
            ...inTheApp,
            `Turn on "Open port ${port} to your tailnet".`,
            'Turn on "Open it again after a restart", and this does not happen again.',
          ],
        },
        overCable,
      ];
    case 'silent':
      return [
        {
          title: 'With root',
          steps: [
            ...inTheApp,
            `Turn "Open port ${port} to your tailnet" off and on again. This lets in the Tailscale address that the phone has now.`,
          ],
        },
        {
          title: 'Without root',
          steps: [
            `Check that Tailscale is connected on ${phone}.`,
            `If a firewall app runs there, let it accept port ${port} from your tailnet.`,
          ],
        },
      ];
    case 'pair':
      return [
        {
          title: 'Once for each computer',
          steps: [
            `On ${phone}, open Developer options, then Wireless debugging, then "Pair device with pairing code".`,
            'Run this command on the computer that controls the phone, with the port from that screen. Then enter the code.',
          ],
          command: `adb pair ${mainAddress(device) ?? phone}:PORT`,
        },
      ];
  }
}

function Steps({ title, steps, command }: Way) {
  return (
    <Section label={title}>
      <YStack gap="$2" px="$1">
        {steps.map((step, index) => (
          <XStack key={step} gap="$2">
            <Text color="$textMuted">{`${index + 1}.`}</Text>
            <Text flex={1}>{step}</Text>
          </XStack>
        ))}
        {command ? (
          <XStack items="center" gap="$2" pl="$3" rounded="$3" bg="$field">
            <Text flex={1} select="text" fontSize="$2">
              {command}
            </Text>
            <CopyButton iconOnly label="Copy the command" text={command} />
          </XStack>
        ) : null}
      </YStack>
    </Section>
  );
}

type HelpProps = { readonly deviceId: string; readonly topic: HelpTopic };

function Help({ deviceId, topic }: HelpProps) {
  const { data: device } = useDevice(deviceId);
  const answer = (value?: 'done') => void SheetManager.hide(sheetId, { payload: value });
  return (
    <BottomSheet id={sheetId} title={titles[topic]} subtitle={device?.displayName}>
      <SheetScroll>
        {device ? waysOf(topic, device).map((way) => <Steps key={way.title} {...way} />) : null}
      </SheetScroll>
      <SheetButtons>
        <SheetButton onPress={() => answer()}>Not now</SheetButton>
        <SheetButton look="primary" onPress={() => answer('done')}>
          Done, try again
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}

export function AdbHelpSheet({ payload }: SheetProps<'adb-help-sheet'>) {
  return payload ? <Help {...payload} /> : null;
}
