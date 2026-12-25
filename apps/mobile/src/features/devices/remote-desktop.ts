import type { Device } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { Linking, Platform } from 'react-native';

import { addressBeside } from './device-facts';

type RemoteDesktop = {
  readonly url: string;
  readonly androidPackage: string;
};

export function remoteDesktopOf(device: Device, hubAddress: string): RemoteDesktop | undefined {
  const address = addressBeside(hubAddress, device);
  if (Platform.OS === 'web' || device.current || address === undefined) return undefined;
  const isIPv6 = address.includes(':');
  switch (device.os.toLowerCase()) {
    case 'windows':
      return {
        url: `rdp://full%20address=s:${isIPv6 ? `%5B${address}%5D` : address}:3389`,
        androidPackage: 'com.microsoft.rdc.androidx',
      };
    case 'macos':
      return {
        url: `vnc://${isIPv6 ? `[${address}]` : address}`,
        androidPackage: 'com.realvnc.viewer.android',
      };
    default:
      return undefined;
  }
}

async function opens(url: string): Promise<boolean> {
  try {
    await Linking.openURL(url);
    return true;
  } catch {
    return false;
  }
}

export async function openRemoteDesktop({ url, androidPackage }: RemoteDesktop): Promise<void> {
  if (await opens(url)) return;
  const store = `market://details?id=${androidPackage}`;
  if (Platform.OS === 'android' && (await opens(store))) return;
  showToast({
    title: 'No remote desktop app',
    message: `Install one that opens ${url.split(':')[0]} links.`,
    tone: 'error',
  });
}
