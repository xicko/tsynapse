import { t } from '@lingui/core/macro';
import { Button, EmptyState } from '@tsynapse/ui';
import { useEffect, useState, type ReactNode } from 'react';
import { View } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { useHubMissing } from '@/events/connection-watch';
import { openScreen } from '@/features/services/open-screen';
import { useThisDevice } from '@/features/settings/use-this-device';
import { refusedLogin } from '@/hub/failure';

import { ConnectScreen } from './connect-screen';

type RefusedLoginProps = {
  readonly why: string;
  readonly busy: boolean;
  readonly onRetry: () => void;
};

function RefusedLogin({ why, busy, onRetry }: RefusedLoginProps) {
  const [elsewhere, setElsewhere] = useState(false);
  const { tailscale } = tsynapseNative;
  if (elsewhere) return <ConnectScreen />;
  return (
    <View role="main" flex={1} bg="$background" justify="center">
      <EmptyState isPage title={t`The hub does not let you in`} message={why}>
        <Button look="primary" busy={busy} onPress={onRetry}>{t`Try again`}</Button>
        {tailscale ? (
          <Button look="outline" onPress={() => openScreen(tailscale.open)}>
            {t`Open Tailscale`}
          </Button>
        ) : null}
        <Button look="outline" onPress={() => setElsewhere(true)}>{t`Use another hub`}</Button>
      </EmptyState>
    </View>
  );
}

export function LoginGate({ children }: { readonly children: ReactNode }) {
  const { error, isFetching, refetch } = useThisDevice();
  const isMissing = useHubMissing();
  const [why, setWhy] = useState<string>();
  const latest = refusedLogin(error);
  if (!isFetching && why !== latest) setWhy(latest);

  useEffect(() => {
    if (isMissing) void refetch();
  }, [isMissing, refetch]);

  if (why === undefined) return children;
  return <RefusedLogin why={why} busy={isFetching} onRetry={() => void refetch()} />;
}
