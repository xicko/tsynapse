import { Button, OfflineState } from '@tsynapse/ui';
import { tsynapseNative, type Tailscale } from 'tsynapse-native';

import { connectTailscale } from '@/features/services/connect-tailscale';
import { openScreen } from '@/features/services/open-screen';
import { useHub } from '@/hub/hub-session';
import { lastHeard } from '@/hub/last-heard';
import { useTailnetStore } from '@/hub/tailnet';
import { clockTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { Reach } from './use-reach';

function useLastAnswer(): string {
  const { hubUrl } = useHub();
  const now = useNow();
  const heard = lastHeard(hubUrl);
  if (heard === undefined) return '';
  return `Its last answer came at ${clockTime(heard, now)}, ${timeAgo(new Date(heard).toISOString(), now)}. `;
}

function TailscaleOff({ tailscale }: { readonly tailscale: Tailscale }) {
  const canConnect = useTailnetStore(({ state }) => state === 'off');
  return (
    <OfflineState
      title="Tailscale is off"
      message={
        canConnect
          ? 'The hub can only be reached through it. This page fills by itself once it is on.'
          : 'The hub can only be reached through it, and its app is not on this phone. Start it the way it was set up here.'
      }
    >
      {canConnect ? (
        <>
          <Button look="primary" onPress={() => connectTailscale(tailscale)}>
            Connect
          </Button>
          <Button look="ghost" onPress={() => openScreen(tailscale.open)}>
            Open Tailscale
          </Button>
        </>
      ) : null}
    </OfflineState>
  );
}

type HubAwayProps = {
  readonly reach: Reach;
  readonly onRetry: () => void;
};

export function HubAway({ reach, onRetry }: HubAwayProps) {
  const lastAnswer = useLastAnswer();
  const { tailscale } = tsynapseNative;
  if (reach === 'no-tailnet' && tailscale) return <TailscaleOff tailscale={tailscale} />;
  if (reach === 'no-network') {
    return (
      <OfflineState
        title="You are offline"
        message="Turn on Wi-Fi or mobile data. This page fills by itself."
        onRetry={onRetry}
      />
    );
  }
  const where = tailscale ? '' : 'Tailscale is on here, and that ';
  return (
    <OfflineState
      title="The hub cannot be reached"
      message={`${lastAnswer}Check that ${where}the computer that runs it is on and connected to your tailnet.`}
      onRetry={onRetry}
    />
  );
}
