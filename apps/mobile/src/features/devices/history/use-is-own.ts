import type { Device } from '@tsynapse/api';

import { useDevices } from '../devices-queries';

export function useIsOwn({ ownerLogin }: Device): boolean {
  const own = useDevices().data?.find(({ current }) => current)?.ownerLogin;
  return !own || !ownerLogin || ownerLogin === own;
}
