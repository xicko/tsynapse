import { opensElsewhere } from '@/navigation/elsewhere';
import { openOnTab } from '@/navigation/places';

export function openChat(deviceId?: string): void {
  const chatWith = deviceId === undefined ? {} : { chatWith: deviceId };
  if (opensElsewhere({ category: 'note', ...chatWith })) return;
  openOnTab({ pathname: '/message', params: { show: deviceId } });
}
