import { ErrorState } from '@tsynapse/ui';

export function NoisyPage({ onRetry }: { readonly onRetry: () => void }) {
  return (
    <ErrorState
      title="The page was closed"
      message="It sent messages to the app without a pause. A page may offer a text now and then."
      onRetry={onRetry}
    />
  );
}
