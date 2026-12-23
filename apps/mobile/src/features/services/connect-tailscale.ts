import { showToast } from '@tsynapse/ui';
import type { Tailscale } from 'tsynapse-native';

export function connectTailscale(tailscale: Tailscale): void {
  tailscale.connect();
  showToast({ title: 'Asked Tailscale to connect' });
}
