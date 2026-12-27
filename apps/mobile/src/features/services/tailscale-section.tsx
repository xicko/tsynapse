import { Link2, Link2Off, SquareArrowOutUpRight } from '@tamagui/lucide-icons';
import { Group, Row, Section, showToast } from '@tsynapse/ui';
import type { ServiceState, Tailscale } from 'tsynapse-native';

import { ExitNodeNote } from '@/events/exit-node-note';

import { connectTailscale } from './connect-tailscale';
import { openScreen } from './open-screen';

type TailscaleSectionProps = {
  readonly tailscale: Tailscale;
  readonly state: ServiceState;
};

export function TailscaleSection({ tailscale, state }: TailscaleSectionProps) {
  if (!state.tailscaleInstalled) return null;
  const disconnect = () => {
    tailscale.disconnect();
    showToast({
      title: 'Asked Tailscale to disconnect',
      message: 'It stays off until you connect it again.',
    });
  };
  return (
    <Section label="Tailscale">
      <Group>
        <Row
          title="Open Tailscale"
          icon={SquareArrowOutUpRight}
          onPress={() => openScreen(tailscale.open)}
        />
        <Row
          title="Connect"
          icon={Link2}
          trailing={null}
          onPress={() => connectTailscale(tailscale)}
        />
        <Row title="Disconnect" icon={Link2Off} trailing={null} onPress={disconnect} />
      </Group>
      <ExitNodeNote inGap="$2" px="$4" fontSize="$2" />
    </Section>
  );
}
