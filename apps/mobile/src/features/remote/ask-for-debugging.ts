import { t } from '@lingui/core/macro';
import type { Api, Device } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { tsynapseNative } from 'tsynapse-native';

import { openScreen } from '@/features/services/open-screen';
import { showFailure } from '@/hub/show-failure';

export function openDebuggingHere(): boolean {
  const { pairing } = tsynapseNative;
  if (!pairing?.isSupported()) return false;
  openScreen(() => pairing.openSettings());
  return true;
}

async function sendMessage(api: Api, { id: deviceId, displayName: phone }: AskedPhone) {
  try {
    await api.POST('/devices/{deviceId}/wireless-debugging', { params: { path: { deviceId } } });
  } catch (error) {
    showFailure(t`Could not send a message to ${phone}`, error);
    return;
  }
  showToast({ title: t`Message sent to ${phone}`, message: t`Press it there.` });
}

export type AskedPhone = Pick<Device, 'id' | 'displayName' | 'current'>;

export function openDebugging(api: Api, phone: AskedPhone): void {
  if (phone.current && openDebuggingHere()) return;
  void sendMessage(api, phone);
}
