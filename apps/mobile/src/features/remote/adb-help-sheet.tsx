import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { BottomSheet, SheetButton, SheetButtons } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { adbPortOf } from '@/features/devices/device-facts';
import { useDevice } from '@/features/devices/devices-queries';

import { Steps, type Way } from './steps';

const sheetId = 'adb-help-sheet';
const usualPort = 5555;

export type HelpTopic = 'closed' | 'silent';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'adb-help-sheet': SheetDefinition<{
      payload: { readonly deviceId: string; readonly topic: HelpTopic };
      returnValue: 'done' | undefined;
    }>;
  }
}

const titles = {
  closed: t`Open ADB again`,
  silent: t`Let ADB through again`,
} as const;

function waysOf(topic: HelpTopic, device: Device): readonly Way[] {
  const { displayName: phone } = device;
  const port = adbPortOf(device) ?? usualPort;
  const inTheApp = [
    t`Open tsynapse on ${phone}.`,
    t`Go to Settings, then Background services, then Wireless ADB.`,
  ];
  const overCable: Way = {
    title: t`Without root`,
    steps: [
      t`Connect ${phone} with a USB cable to a computer that has adb.`,
      t`Run this command there. The port stays open until the phone restarts.`,
    ],
    command: `adb tcpip ${port}`,
  };
  switch (topic) {
    case 'closed':
      return [
        {
          title: t`With root`,
          steps: [
            ...inTheApp,
            t`Turn on "Open to your tailnet" for port ${port}.`,
            t`Turn on "Open it again after a restart", and this does not happen again.`,
          ],
        },
        overCable,
      ];
    case 'silent':
      return [
        {
          title: t`With root`,
          steps: [
            ...inTheApp,
            t`Turn "Open to your tailnet" off and on again. This lets in the Tailscale address that the phone has now.`,
          ],
        },
        {
          title: t`Without root`,
          steps: [
            t`Check that Tailscale is connected on ${phone}.`,
            t`If a firewall app runs there, let it accept port ${port} from your tailnet.`,
          ],
        },
      ];
  }
}

type HelpProps = { readonly deviceId: string; readonly topic: HelpTopic };

function Help({ deviceId, topic }: HelpProps) {
  const { data: device } = useDevice(deviceId);
  const answer = (value?: 'done') => void SheetManager.hide(sheetId, { payload: value });
  return (
    <BottomSheet id={sheetId} title={titles[topic]} subtitle={device?.displayName}>
      {device ? waysOf(topic, device).map((way) => <Steps key={way.title} {...way} />) : null}
      <SheetButtons>
        <SheetButton icon="later" onPress={() => answer()}>
          {t`Not now`}
        </SheetButton>
        <SheetButton look="primary" icon="agree" onPress={() => answer('done')}>
          {t`Done, try again`}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}

export function AdbHelpSheet({ payload }: SheetProps<'adb-help-sheet'>) {
  return payload ? <Help {...payload} /> : null;
}
