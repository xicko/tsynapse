import { t } from '@lingui/core/macro';
import type { Device, Node, WakeCheck } from '@tsynapse/api';

import { lackOf } from '@/features/nodes/capabilities';
import { sentence } from '@/sentences/sentence';

export type Fix = {
  readonly title: string;
  readonly help: string;
  readonly command?: string;
};

type System = 'mac' | 'windows' | 'linux' | 'other';

function systemOf({ os }: Pick<Device, 'os'>): System {
  const name = os.toLowerCase();
  if (name.startsWith('mac') || name === 'darwin') return 'mac';
  if (name.startsWith('win')) return 'windows';
  return name === 'linux' ? 'linux' : 'other';
}

const plainName = /^[\w.:-]+$/;

const inDeviceManager = ({ card }: WakeCheck) =>
  card
    ? t`Open Device Manager > Network adapters and the properties of ${card}.`
    : t`Open Device Manager > Network adapters and the properties of the network card.`;

const magicPacket: Partial<Record<System, (check: WakeCheck) => Fix>> = {
  windows: (check) => ({
    title: check.card
      ? t`${check.card} does not listen for the wake packet`
      : t`The network card does not listen for the wake packet`,
    help: [
      inDeviceManager(check),
      t`Under Advanced, set "Wake on Magic Packet" to Enabled. With Modern Standby its name ends with "S0ix power state".`,
    ].join(' '),
  }),
  linux: (check) => ({
    title: check.card
      ? t`Wake on LAN is off for ${check.card}`
      : t`Wake on LAN is off for the network card`,
    help: t`It lasts until the next start. To keep it, set wakeonlan in netplan or 802-3-ethernet.wake-on-lan in NetworkManager.`,
    ...(check.card && plainName.test(check.card)
      ? { command: `sudo ethtool -s ${check.card} wol g` }
      : {}),
  }),
};

const fixes: Readonly<Record<string, (check: WakeCheck, system: System) => Fix | undefined>> = {
  cable: ({ card = t`Wi-Fi` }, system) =>
    system === 'mac'
      ? {
          title: t`It is on Wi-Fi`,
          help: t`A Mac can wake over Wi-Fi, but not with every access point. A cable is safer.`,
        }
      : {
          title: t`It has no network cable`,
          help: [
            t`It uses ${card}.`,
            t`Connect it to the router with a cable, because waking over Wi-Fi rarely works.`,
          ].join(' '),
        },
  'network-access': () => ({
    title: t`Wake for network access is off`,
    help: t`Turn it on in the energy or battery settings of the Mac. Or run this command.`,
    command: 'sudo pmset -c womp 1',
  }),
  'magic-packet': (check, system) => magicPacket[system]?.(check),
  'may-wake': (check) => ({
    title: check.card
      ? t`${check.card} may not wake the computer`
      : t`The network card may not wake the computer`,
    help: [
      inDeviceManager(check),
      t`Under Power Management, turn on "Allow this device to wake the computer".`,
    ].join(' '),
  }),
  'fast-startup': () => ({
    title: t`Fast Startup is on`,
    help: t`Turn it off under Control Panel > Power Options > "Choose what the power buttons do".`,
  }),
  battery: () => ({
    title: t`It wakes only with the power adapter`,
    help: t`Keep the adapter connected, or choose "Always" for "Wake for network access" in the battery settings.`,
  }),
  login: () => ({
    title: t`It waits for a login after a restart`,
    help: t`Tailscale connects it only when somebody logs in there. Run this command on it once to change that.`,
    command: 'tailscale set --unattended=true',
  }),
};

function unknownFix({ name, state }: WakeCheck): Fix {
  const title = sentence(name.replaceAll('-', ' ')).slice(0, -1);
  return {
    title,
    help: state === 'missing' ? t`This is not set up for waking.` : t`Update the app to read more.`,
  };
}

export function fixOf(check: WakeCheck, device: Pick<Device, 'os'>): Fix {
  return fixes[check.name]?.(check, systemOf(device)) ?? unknownFix(check);
}

const unreadNames: Readonly<Record<string, string>> = {
  cable: t`how it is connected to the network`,
  'network-access': t`"Wake for network access"`,
  'magic-packet': t`whether its network card listens for the wake packet`,
  'may-wake': t`whether its network card may wake it`,
  'fast-startup': t`Fast Startup`,
  battery: t`what happens on battery`,
  login: t`whether it waits for a login after a restart`,
};

export function unreadOf(checks: readonly WakeCheck[]): readonly string[] {
  return checks
    .filter(({ state }) => state === 'unknown')
    .map(({ name }) => unreadNames[name] ?? name.replaceAll('-', ' '));
}

export function whyUnread(node: Node | undefined): string {
  if (!node?.connected || node.capabilities.includes('wake')) {
    return t`Known once the computer was on with tsynapse up to date.`;
  }
  const lack = lackOf(node, 'wake');
  return lack
    ? sentence(lack.reason)
    : t`tsynapse may not look there. Install again and add wake to its --capabilities.`;
}

export function doubtAbout(device: Pick<Device, 'os' | 'wakeReadiness'>): string | undefined {
  const missing = device.wakeReadiness?.checks.find(({ state }) => state === 'missing');
  return missing && t`The signal may not reach it: ${{ title: fixOf(missing, device).title }}`;
}
