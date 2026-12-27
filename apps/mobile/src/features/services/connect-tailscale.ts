import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import type { Tailscale } from 'tsynapse-native';

export function connectTailscale(tailscale: Tailscale): void {
  tailscale.connect();
  showToast({ title: t`Asked Tailscale to connect` });
}
