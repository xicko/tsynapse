import type { Device } from '@tsynapse/api';
import { SquareTerminal } from '@tamagui/lucide-icons';

import { kindOf, mainAddress, systemOf } from '@/features/devices/device-facts';
import { pictures } from '@/features/devices/device-mark';
import { useDevices } from '@/features/devices/devices-queries';
import { useChangePower } from '@/features/devices/power/use-power';
import { deviceMenu, openDevice } from '@/features/devices/use-device-menu';
import { useWaker } from '@/features/devices/use-wake';
import { useRecipients } from '@/features/files/use-recipients';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { likelySize } from '@/features/terminals/terminal-store';
import { useOpenTerminal } from '@/features/terminals/terminals-queries';
import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import type { Entry } from './entry';
import type { Part } from './part';

const sentences: Readonly<Record<string, string>> = {
  send: 'Send files to',
  shell: 'Phone control of',
  screen: 'Open the screen of',
  wake: 'Wake',
  sleep: 'Sleep',
  'shut-down': 'Shut down',
  restart: 'Restart',
  lock: 'Lock',
  'copy-ip': 'Copy the IP of',
  rename: 'Rename',
};

const staysHere = new Set(['wake', 'sleep', 'shut-down', 'restart', 'lock', 'copy-ip']);

function deviceEntry(device: Device): Entry {
  return {
    id: `device ${device.id}`,
    kind: 'Device',
    label: device.displayName,
    detail: [device.online ? 'Online' : 'Offline', systemOf(device)].filter(Boolean).join(' · '),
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
  const actionsOf = (device: Device) =>
    deviceMenu(device, {
      wake: () => wake(device),
      waking: isWaking(device),
      takesFiles: targets.some(({ id }) => id === device.id),
      changePower,
    }).flatMap(({ name, icon, blocked, run }): readonly Entry[] => {
      const sentence = sentences[name];
      if (!sentence || !icon) return [];
      return [
        {
          id: `${name} ${device.id}`,
          kind: 'Action',
          label: `${sentence} ${device.displayName}`,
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
  const { mutateAsync } = useOpenTerminal();
  const size = likelySize(useContentSize());
  const openOn = async (nodeId: string, computer: string) => {
    try {
      const { id } = await mutateAsync({ nodeId, ...size });
      openOnTab({ pathname: '/terminal', params: { id } });
    } catch (error) {
      showFailure(`Could not open a terminal on ${computer}`, error);
    }
  };
  const entries = hostsOf(data).map(({ node: { id, displayName }, obstacle }): Entry => ({
    id: `new terminal ${id}`,
    kind: 'Action',
    label: `New terminal on ${displayName}`,
    words: 'open shell console',
    icon: SquareTerminal,
    blocked: obstacle?.title,
    run: () => void openOn(id, displayName),
  }));
  return { entries, isPending, isError };
}
