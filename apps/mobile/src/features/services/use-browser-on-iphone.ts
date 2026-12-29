import { t } from '@lingui/core/macro';
import { useDevices } from '@/features/devices/devices-queries';
import { useItemsOf } from '@/queries/items-of';

export function useBrowserOnIphone(): boolean {
  const devices = useItemsOf(useDevices(), t`devices`);
  return devices.some(({ current, os }) => current && os.toLowerCase() === 'ios');
}
