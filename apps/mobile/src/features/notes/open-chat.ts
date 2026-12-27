import { openOnTab } from '@/navigation/places';

export const openChat = (deviceId: string): void =>
  openOnTab({ pathname: '/message', params: { show: deviceId } });
