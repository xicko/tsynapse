import { t } from '@lingui/core/macro';
import { confirm, Group, Row, Section, showToast } from '@tsynapse/ui';
import type { ServiceState, Tailscale } from 'tsynapse-native';

import { ExitNodeNote } from '@/events/exit-node-note';

import { connectTailscale } from './connect-tailscale';
import { openScreen } from './open-screen';

type TailscaleSectionProps = {
  readonly tailscale: Tailscale;
  readonly state: ServiceState;
};

function askToDisconnect(): Promise<boolean> {
  return confirm({
    title: t`Disconnect Tailscale?`,
    message: t`This phone does not reach the hub until you connect it again here.`,
    confirmLabel: t`Disconnect`,
    icon: 'disconnect',
    because: 'lost',
  });
}

export function TailscaleSection({ tailscale, state }: TailscaleSectionProps) {
  if (!state.tailscaleInstalled) return null;
  const disconnect = async () => {
    if (!(await askToDisconnect())) return;
    tailscale.disconnect();
    showToast({
      title: t`Asked Tailscale to disconnect`,
      message: t`It stays off until you connect it again.`,
    });
  };
  return (
    <Section label="Tailscale">
      <Group>
        <Row title={t`Open Tailscale`} icon="open" onPress={() => openScreen(tailscale.open)} />
        <Row
          title={t`Connect`}
          icon="connect"
          trailing={null}
          onPress={() => connectTailscale(tailscale)}
        />
        <Row
          title={t`Disconnect`}
          icon="disconnect"
          trailing={null}
          onPress={() => void disconnect()}
        />
      </Group>
      <ExitNodeNote inGap="$2" px="$4" fontSize="$2" />
    </Section>
  );
}
