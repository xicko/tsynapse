import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { SquareTerminal } from '@tamagui/lucide-icons';

import { kindOf, mainAddress, systemOf } from '@/features/devices/device-facts';
import { pictures } from '@/features/devices/device-mark';
import { useDevices } from '@/features/devices/devices-queries';
import { useChangePower } from '@/features/devices/power/use-power';
import { useWaysToScreens } from '@/features/devices/remote-desktop';
import { openDevice } from '@/features/devices/open-device';
import { deviceMenu } from '@/features/devices/use-device-menu';
import { useWaker } from '@/features/devices/use-wake';
import { useRecipients } from '@/features/files/use-recipients';
import { useHasChat } from '@/features/notes/notes-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

import type { Entry } from './entry';
import type { Part } from './part';

const sentences: Readonly<Record<string, (device: string) => string>> = {
  chat: (device) => t`Chat with ${device}`,
  send: (device) => t`Send files to ${device}`,
  shell: (device) => t`Phone control of ${device}`,
  screen: (device) => t`Open the screen of ${device}`,
  wake: (device) => t`Wake ${device}`,
  sleep: (device) => t`Sleep ${device}`,
  'shut-down': (device) => t`Shut down ${device}`,
  restart: (device) => t`Restart ${device}`,
  lock: (device) => t`Lock ${device}`,
  'copy-ip': (device) => t`Copy the IP of ${device}`,
  rename: (device) => t`Rename ${device}`,
};

const staysHere = new Set(['wake', 'sleep', 'shut-down', 'restart', 'lock', 'copy-ip']);

function deviceEntry(device: Device): Entry {
  return {
    id: `device ${device.id}`,
    kind: 'Device',
    label: device.displayName,
    detail: [device.online ? t`Online` : t`Offline`, systemOf(device)].filter(Boolean).join(' · '),
    words: `${device.name} ${mainAddress(device) ?? ''} ${device.facts?.model ?? ''}`,
    icon: pictures[kindOf(device)],
    run: () => openDevice(device),
  };
}

export function useDeviceEntries(): Part {
  const { data = [], isPending, isError } = useDevices();
  const { wake, isWaking } = useWaker();
  const changePower = useChangePower();
  const targets = useRecipients();
  const ways = useWaysToScreens();
  const hasChat = useHasChat();
  const actionsOf = (device: Device) =>
    deviceMenu(device, {
      wake: () => wake(device),
      waking: isWaking(device),
      hasChat: hasChat(device.id),
      takesFiles: targets.some(({ id }) => id === device.id),
      changePower,
      ways,
    }).flatMap(({ name, icon, blocked, run }): readonly Entry[] => {
      const sentence = sentences[name];
      if (!sentence || !icon) return [];
      return [
        {
          id: `${name} ${device.id}`,
          kind: 'Action',
          label: sentence(device.displayName),
          words: name,
          icon,
          blocked,
          staysHere: staysHere.has(name),
          run,
        },
      ];
    });
  const entries = [...data.map(deviceEntry), ...data.flatMap(actionsOf)];
  return { entries, isPending, isError };
}

export function useComputerEntries(): Part {
  const { data = [], isPending, isError } = useNodes();
  const { openOn } = useNewTerminal();
  const entries = hostsOf(data).map(({ node, obstacle }): Entry => {
    const { id, displayName: computer } = node;
    return {
      id: `new terminal ${id}`,
      kind: 'Action',
      label: t`New terminal on ${computer}`,
      words: 'open shell console',
      icon: SquareTerminal,
      blocked: obstacle?.title,
      run: () => void openOn(node),
    };
  });
  return { entries, isPending, isError };
}
