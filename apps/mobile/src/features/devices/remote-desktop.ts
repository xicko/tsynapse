import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { Linking, Platform } from 'react-native';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useHubAddress } from '@/hub/use-hub-address';

import { addressBeside } from './device-facts';

const systems = ['windows', 'macos'] as const;
const none: readonly string[] = [];

const phoneApps = {
  windows: 'com.microsoft.rdc.androidx',
  macos: 'com.realvnc.viewer.android',
};

export type WaysToScreens = {
  readonly hubAddress: string;
  readonly screens: readonly string[];
};

type RemoteDesktop = {
  readonly system: (typeof systems)[number];
  readonly address: string;
};

export function useWaysToScreens(): WaysToScreens {
  const hubAddress = useHubAddress();
  const onThisComputer = useDesktopStore(({ state }) => state?.screens ?? none);
  const isPhone = Platform.OS !== 'web' && !findShell();
  return { hubAddress, screens: isPhone ? systems : onThisComputer };
}

export function remoteDesktopOf(
  device: Device,
  { hubAddress, screens }: WaysToScreens,
): RemoteDesktop | undefined {
  const address = addressBeside(hubAddress, device);
  const system = systems.find((known) => known === device.os.toLowerCase());
  if (device.current || !address || !system || !screens.includes(system)) return undefined;
  return { system, address };
}

export function linkTo({ system, address }: RemoteDesktop): string {
  const isIPv6 = address.includes(':');
  if (system === 'macos') return `vnc://${isIPv6 ? `[${address}]` : address}`;
  return `rdp://full%20address=s:${isIPv6 ? `%5B${address}%5D` : address}:3389`;
}

async function opens(url: string): Promise<boolean> {
  try {
    await Linking.openURL(url);
    return true;
  } catch {
    return false;
  }
}

async function openHere(shell: DesktopShell, { system, address }: RemoteDesktop): Promise<void> {
  try {
    await shell.openScreen(system, address);
  } catch (error) {
    const message = error instanceof Error ? error.message : undefined;
    showToast({ title: t`Could not open the screen`, message, tone: 'error' });
  }
}

export async function openRemoteDesktop(remoteDesktop: RemoteDesktop): Promise<void> {
  const shell = findShell();
  if (shell) return openHere(shell, remoteDesktop);
  const url = linkTo(remoteDesktop);
  if (await opens(url)) return;
  const store = `market://details?id=${phoneApps[remoteDesktop.system]}`;
  if (Platform.OS === 'android' && (await opens(store))) return;
  const [scheme = ''] = url.split(':');
  showToast({
    title: t`No remote desktop app`,
    message: t`Install one that opens ${scheme} links.`,
    tone: 'error',
  });
}
