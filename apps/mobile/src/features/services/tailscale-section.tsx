import { Link2, Link2Off, SquareArrowOutUpRight } from '@tamagui/lucide-icons';
import { Section, showToast } from '@tsynapse/ui';
import { Button, YGroup } from 'tamagui';
import type { ServiceState, Tailscale } from 'tsynapse-native';

import { openScreen } from './open-screen';
import { Hint } from './service-rows';

type TailscaleSectionProps = {
  readonly tailscale: Tailscale;
  readonly state: ServiceState;
};

export function TailscaleSection({ tailscale, state }: TailscaleSectionProps) {
  if (!state.tailscaleInstalled) {
    return (
      <Section label="Tailscale">
        <Hint>
          The Tailscale app is not on this phone. When Tailscale runs without it, such as from a
          root module, tsynapse uses it but cannot connect or disconnect it.
        </Hint>
      </Section>
    );
  }
  const connect = () => {
    tailscale.connect();
    showToast({ title: 'Asked Tailscale to connect' });
  };
  const disconnect = () => {
    tailscale.disconnect();
    showToast({
      title: 'Asked Tailscale to disconnect',
      message: state.connectionService ? 'The connection service connects it again.' : undefined,
    });
  };
  return (
    <Section label="Tailscale">
      <YGroup gap="$0.5">
        <Button
          justify="flex-start"
          icon={SquareArrowOutUpRight}
          onPress={() => openScreen(tailscale.open)}
        >
          Open Tailscale
        </Button>
        <Button justify="flex-start" icon={Link2} onPress={connect}>
          Connect
        </Button>
        <Button justify="flex-start" icon={Link2Off} onPress={disconnect}>
          Disconnect
        </Button>
      </YGroup>
    </Section>
  );
}
