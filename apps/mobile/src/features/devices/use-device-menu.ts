import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import {
  Copy,
  Info,
  MessageCircle,
  Pencil,
  Power,
  ScreenShare,
  Send,
  Smartphone,
} from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { useRecipients } from '@/features/files/use-recipients';
import { useHasChat } from '@/features/notes/notes-queries';
import { openChat } from '@/features/notes/open-chat';
import { openShell } from '@/features/remote/open-shell';
import { ruleItem } from '@/features/rules/rule-start';
import { openSheet } from '@/sheets/open-sheet';

import { isAndroid, isComputer, mainAddress, takesControl } from './device-facts';
import { macAddressOf } from './mac-address';
import { openDevice } from './open-device';
import { possiblePower } from './power/power-menu';
import { isRestarting } from './power/power-view';
import { useChangePower, type ChangePower } from './power/use-power';
import { useWaysToScreens, type WaysToScreens } from './remote-desktop';
import { useWake } from './use-wake';
import { whyNobodyWakes } from './wake-help';
import { wayToScreen } from './way-to-screen';

function whyNotWaked(device: Device, waking: boolean): string | undefined {
  if (device.current || device.online) return t`It is on`;
  if (isRestarting(device)) return t`It restarts now`;
  return waking ? t`It is waking` : whyNobodyWakes(device);
}

type Abilities = {
  readonly wake: () => void;
  readonly waking: boolean;
  readonly takesFiles: boolean;
  readonly hasChat: boolean;
  readonly changePower: ChangePower;
  readonly ways: WaysToScreens;
};

export function deviceMenu(
  device: Device,
  { wake, waking, takesFiles, hasChat, changePower, ways }: Abilities,
): readonly MenuItem[] {
  const { id, displayName, online } = device;
  const address = mainAddress(device);
  const screen = wayToScreen(device, ways);
  const offline = online ? undefined : t`Offline`;
  const items: MenuItem[] = [
    { name: 'open', label: t`Details`, icon: Info, run: () => openDevice(device) },
  ];
  if (hasChat) {
    items.push({ name: 'chat', label: t`Chat`, icon: MessageCircle, run: () => openChat(id) });
  }
  if (takesFiles) {
    const run = () => openUploadSheet([], id);
    items.push({ name: 'send', label: t`Send files`, icon: Send, run });
  }
  if (isAndroid(device) && takesControl(device)) {
    const run = () => openShell(id);
    items.push({ name: 'shell', label: t`Phone control`, icon: Smartphone, blocked: offline, run });
  }
  if (screen) {
    const { wakes, blocked, open: run } = screen;
    const label = wakes ? t`Wake and open screen` : t`Open screen`;
    items.push({ name: 'screen', label, icon: ScreenShare, blocked, run });
  }
  const staysOn = device.hostsHub === true;
  const takesPower = online && device.power !== undefined && !staysOn;
  if (!takesPower && isComputer(device) && macAddressOf(device) && !staysOn) {
    const blocked = whyNotWaked(device, waking);
    items.push({ name: 'wake', label: t`Wake`, icon: Power, blocked, run: wake });
  }
  if (!staysOn && !device.keyExpired) {
    items.push(ruleItem({ trigger: online ? 'device-on' : 'device-off', deviceId: id }));
  }
  const part = t`Name and address`;
  if (address) {
    const run = () => void copyText(address, 'IP');
    items.push({ name: 'copy-ip', label: t`Copy IP`, icon: Copy, part, run });
  }
  const copyName = () => void copyText(displayName, t`Name`);
  const rename = () => void openSheet('device-name-sheet', { deviceId: id });
  return [
    ...items,
    { name: 'copy-name', label: t`Copy name`, icon: Copy, part, run: copyName },
    { name: 'rename', label: t`Rename`, icon: Pencil, part, run: rename },
    ...(takesPower ? possiblePower(device, changePower) : []),
  ];
}

export function useDeviceMenu(device: Device): readonly MenuItem[] {
  const takesFiles = useRecipients().some(({ id }) => id === device.id);
  const hasChat = useHasChat()(device.id);
  const abilities = {
    ...useWake(device),
    changePower: useChangePower(),
    ways: useWaysToScreens(),
  };
  return deviceMenu(device, { ...abilities, takesFiles, hasChat });
}
