import type { Device } from '@tsynapse/api';
import {
  Copy,
  Info,
  Pencil,
  Power,
  ScreenShare,
  Send,
  SlidersHorizontal,
  Smartphone,
} from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';
import { SheetManager } from 'react-native-actions-sheet';

import { copyText } from '@/components/copy-text';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { useRecipients } from '@/features/files/use-recipients';
import { openShell } from '@/features/remote/open-shell';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import { adbAddress, isAndroid, isComputer, mainAddress } from './device-facts';
import { macAddressOf } from './mac-address';
import { possiblePower } from './power/power-menu';
import { isRestarting } from './power/power-view';
import { useChangePower, type ChangePower } from './power/use-power';
import { useWaysToScreens, type WaysToScreens } from './remote-desktop';
import { showControls, wayToScreen } from './show-controls';
import { useWake } from './use-wake';
import { whyNobodyWakes } from './wake-help';

export function openDevice({ id }: Pick<Device, 'id'>): void {
  if (hasDetails()) openOnTab({ pathname: '/devices', params: { show: id } });
  else router.push({ pathname: '/devices/[deviceId]', params: { deviceId: id } });
}

function whyNotWaked(device: Device, waking: boolean): string | undefined {
  if (device.current || device.online) return 'It is on';
  if (isRestarting(device)) return 'It restarts now';
  return waking ? 'It is waking' : whyNobodyWakes(device);
}

type Abilities = {
  readonly wake: () => void;
  readonly waking: boolean;
  readonly takesFiles: boolean;
  readonly changePower: ChangePower;
  readonly ways: WaysToScreens;
};

export function deviceMenu(
  device: Device,
  { wake, waking, takesFiles, changePower, ways }: Abilities,
): readonly MenuItem[] {
  const { id, displayName, online } = device;
  const address = mainAddress(device);
  const screen = wayToScreen(device, ways);
  const offline = online ? undefined : 'Offline';
  const items: MenuItem[] = [
    { name: 'open', label: 'Details', icon: Info, run: () => openDevice(device) },
  ];
  if (takesFiles) {
    const run = () => openUploadSheet([], id);
    items.push({ name: 'send', label: 'Send files', icon: Send, run });
  }
  if (isAndroid(device) && adbAddress(device)) {
    const run = () => openShell(id);
    items.push({ name: 'shell', label: 'Phone control', icon: Smartphone, blocked: offline, run });
  }
  if (screen) {
    const { wakes, blocked, open: run } = screen;
    const label = wakes ? 'Wake and open screen' : 'Open screen';
    items.push({ name: 'screen', label, icon: ScreenShare, blocked, run });
  }
  const staysOn = device.hostsHub === true;
  if (online && device.power && !staysOn) {
    items.push(...possiblePower(device, changePower));
  } else if (isComputer(device) && macAddressOf(device) && !staysOn) {
    const blocked = whyNotWaked(device, waking);
    items.push({ name: 'wake', label: 'Wake', icon: Power, blocked, run: wake });
  }
  if (address) {
    const run = () => void copyText(address, 'IP');
    items.push({ name: 'copy-ip', label: 'Copy IP', icon: Copy, run });
  }
  const copyName = () => void copyText(displayName, 'Name');
  const rename = () => void SheetManager.show('device-name-sheet', { payload: { deviceId: id } });
  return [
    ...items,
    { name: 'copy-name', label: 'Copy name', icon: Copy, run: copyName },
    { name: 'rename', label: 'Rename', icon: Pencil, run: rename },
    {
      name: 'more',
      label: 'All controls',
      icon: SlidersHorizontal,
      run: () => showControls(device),
    },
  ];
}

export function useDeviceMenu(device: Device): readonly MenuItem[] {
  const takesFiles = useRecipients().some(({ id }) => id === device.id);
  const abilities = {
    ...useWake(device),
    changePower: useChangePower(),
    ways: useWaysToScreens(),
  };
  return deviceMenu(device, { ...abilities, takesFiles });
}
