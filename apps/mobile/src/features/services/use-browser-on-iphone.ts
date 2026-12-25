import { useDevices } from '@/features/devices/devices-queries';

export function useBrowserOnIphone(): boolean {
  const { data: devices = [] } = useDevices();
  return devices.some(({ current, os }) => current && os.toLowerCase() === 'ios');
}
