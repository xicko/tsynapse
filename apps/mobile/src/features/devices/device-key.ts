import type { Device } from '@tsynapse/api';

const day = 86_400_000;
const daysOfWarning = 14;

export const machinesPage = 'https://login.tailscale.com/admin/machines';

export function keyWarning(
  { keyExpired, keyExpiresAt }: Pick<Device, 'keyExpired' | 'keyExpiresAt'>,
  now: number,
): string | undefined {
  if (keyExpired) return 'Key expired';
  if (keyExpiresAt === undefined) return undefined;
  const days = Math.ceil((Date.parse(keyExpiresAt) - now) / day);
  if (days > daysOfWarning) return undefined;
  if (days <= 0) return 'Key expired';
  return days === 1 ? 'Key expires within a day' : `Key expires in ${days} days`;
}
