import { t } from '@lingui/core/macro';
import { Button, OfflineState } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { tsynapseNative, type Tailscale } from 'tsynapse-native';

import { QuietCat } from '@/features/devices/characters/quiet-cat';
import { connectTailscale } from '@/features/services/connect-tailscale';
import { openScreen } from '@/features/services/open-screen';
import { useHub } from '@/hub/hub-session';
import { lastHeard } from '@/hub/last-heard';
import { useTailnetStore } from '@/hub/tailnet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useSaysItself } from './use-news';
import type { Reach } from './use-reach';

function useLastAnswer(): string | undefined {
  const { hubUrl } = useHub();
  const now = useNow();
  const heard = lastHeard(hubUrl);
  if (heard === undefined) return undefined;
  const time = clockTime(heard, now);
  return t`Its last answer came at ${time}.`;
}

type TailscaleOffProps = {
  readonly picture: ReactElement | undefined;
  readonly tailscale: Tailscale | null;
};

function TailscaleOff({ picture, tailscale }: TailscaleOffProps) {
  const canConnect = useTailnetStore(({ state }) => state === 'off');
  if (!tailscale) {
    return (
      <OfflineState
        picture={picture}
        title={t`Tailscale is off`}
        message={t`The hub can only be reached through it. Turn it on in its app, and this page fills by itself.`}
      />
    );
  }
  return (
    <OfflineState
      picture={picture}
      title={t`Tailscale is off`}
      message={
        canConnect
          ? t`The hub can only be reached through it. This page fills by itself once it is on.`
          : t`The hub can only be reached through it, and its app is not on this phone. Start it the way it was set up here.`
      }
    >
      {canConnect ? (
        <>
          <Button look="primary" onPress={() => connectTailscale(tailscale)}>
            {t`Connect`}
          </Button>
          <Button look="outline" onPress={() => openScreen(tailscale.open)}>
            {t`Open Tailscale`}
          </Button>
        </>
      ) : null}
    </OfflineState>
  );
}

type HubAwayProps = {
  readonly isPage: boolean;
  readonly reach: Reach;
  readonly onRetry: () => void;
};

export function HubAway({ isPage, reach, onRetry }: HubAwayProps) {
  useSaysItself('connection', 'away');
  const lastAnswer = useLastAnswer();
  const { tailscale } = tsynapseNative;
  const tailscaleIsOn = useTailnetStore(({ state, known }) => known && state === 'ok');
  const picture = isPage ? <QuietCat scene="looksAround" /> : undefined;
  if (reach === 'no-tailnet') return <TailscaleOff picture={picture} tailscale={tailscale} />;
  if (reach === 'no-network') {
    return (
      <OfflineState
        picture={picture}
        title={t`You are offline`}
        message={t`Turn on Wi-Fi or mobile data. This page fills by itself.`}
        onRetry={onRetry}
      />
    );
  }
  const whatToCheck = tailscaleIsOn
    ? t`Check that the computer that runs it is on and connected to your tailnet.`
    : t`Check that Tailscale is on here, and that the computer that runs it is on and connected to your tailnet.`;
  return (
    <OfflineState
      picture={picture}
      title={t`The hub cannot be reached`}
      message={[lastAnswer, whatToCheck].filter(Boolean).join(' ')}
      onRetry={onRetry}
    />
  );
}
