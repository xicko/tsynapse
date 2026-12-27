import { t } from '@lingui/core/macro';

export function firstLabel(deviceName: string): string {
  return deviceName.split('.')[0] || t`Unknown device`;
}
