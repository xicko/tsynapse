import { t } from '@lingui/core/macro';
import { Button, ErrorState, Reveal, Text } from '@tsynapse/ui';
import type { ErrorBoundaryProps } from 'expo-router';
import { useEffect, useState, type ReactElement } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { LoneCat } from '@/features/devices/characters/quiet-cat';
import { CopyButton } from '@/features/devices/copy-button';
import { useHubStore } from '@/hub/hub-store';
import { isMissingScript, MissingScript } from '@/page/missing-script';
import { isPageOfHub } from '@/page/page-of-hub';
import { forgetSavedQueries } from '@/saved/saved-queries';

type StoppedProps = ErrorBoundaryProps & {
  readonly picture?: ReactElement;
  readonly title: string;
  readonly message: string;
  readonly tell: () => void;
};

const appFailed = () => tsynapseNative.updates?.appFailed();
const pageFailed = () => tsynapseNative.updates?.pageFailed();

function Details({ text }: { readonly text: string }) {
  const [open, setOpen] = useState(false);
  return (
    <YStack items="center" width="100%">
      <Button look="ghost" aria-expanded={open} onPress={() => setOpen(!open)}>
        {open ? t`Hide details` : t`Details`}
      </Button>
      <Reveal open={open}>
        <YStack items="center" gap="$3" pt="$2">
          <Text text="center" maxW="$width.narrow" fontSize="$2" color="$textMuted">
            {text}
          </Text>
          <CopyButton label={t`Copy`} text={text} />
        </YStack>
      </Reveal>
    </YStack>
  );
}

function Stopped({ picture, title, message, tell, error, retry }: StoppedProps) {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const isMissing = hubUrl !== null && isMissingScript(error) && isPageOfHub(hubUrl);

  useEffect(() => {
    if (isMissing) return;
    forgetSavedQueries();
    tell();
  }, [isMissing, tell]);

  if (isMissing) return <MissingScript hubUrl={hubUrl} />;
  return (
    <ErrorState picture={picture} title={title} message={message} onRetry={() => void retry()}>
      <Details text={error.message} />
    </ErrorState>
  );
}

export function AppErrorBoundary(props: ErrorBoundaryProps) {
  return (
    <Stopped
      {...props}
      title={t`The app stopped working`}
      message={t`Something went wrong. Try again.`}
      tell={appFailed}
    />
  );
}

export function PageErrorBoundary(props: ErrorBoundaryProps) {
  return (
    <Stopped
      {...props}
      picture={<LoneCat scene="liesFlat" />}
      title={t`This page stopped working`}
      message={t`Try again, or open another page.`}
      tell={pageFailed}
    />
  );
}
