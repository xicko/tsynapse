import { Button, ErrorState, Reveal, Text } from '@tsynapse/ui';
import type { ErrorBoundaryProps } from 'expo-router';
import { useEffect, useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { CopyButton } from '@/features/devices/copy-button';
import { useHubStore } from '@/hub/hub-store';
import { isMissingScript, MissingScript } from '@/page/missing-script';
import { isPageOfHub } from '@/page/page-of-hub';
import { forgetSavedQueries } from '@/saved/saved-queries';

type StoppedProps = ErrorBoundaryProps & {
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
        {open ? 'Hide details' : 'Details'}
      </Button>
      <Reveal open={open}>
        <YStack items="center" gap="$3" pt="$2">
          <Text text="center" maxW="$width.narrow" fontSize="$2" color="$textMuted">
            {text}
          </Text>
          <CopyButton label="Copy" text={text} />
        </YStack>
      </Reveal>
    </YStack>
  );
}

function Stopped({ title, message, tell, error, retry }: StoppedProps) {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const isMissing = hubUrl !== null && isMissingScript(error) && isPageOfHub(hubUrl);

  useEffect(() => {
    if (isMissing) return;
    forgetSavedQueries();
    tell();
  }, [isMissing, tell]);

  if (isMissing) return <MissingScript hubUrl={hubUrl} />;
  return (
    <ErrorState title={title} message={message} onRetry={() => void retry()}>
      <Details text={error.message} />
    </ErrorState>
  );
}

export function AppErrorBoundary(props: ErrorBoundaryProps) {
  return (
    <Stopped
      {...props}
      title="The app stopped working"
      message="Something went wrong. Try again."
      tell={appFailed}
    />
  );
}

export function PageErrorBoundary(props: ErrorBoundaryProps) {
  return (
    <Stopped
      {...props}
      title="This page stopped working"
      message="Try again, or open another page."
      tell={pageFailed}
    />
  );
}
