import { t } from '@lingui/core/macro';
import { LoadingState } from '@tsynapse/ui';
import { LoadingShape } from '@tsynapse/ui/show/skeleton';
import { useEffect, useState, type ReactElement } from 'react';
import { View } from 'react-native';

import { useAskAgain } from './ask-again';
import { long } from './takes-long';

const place = { flex: 1, minHeight: 0, overflow: 'hidden' } as const;

type WaitingStateProps = { readonly message: string; readonly shape?: ReactElement | undefined };

export function WaitingState({ message, shape }: WaitingStateProps) {
  const [isLong, setLong] = useState(false);
  const askAgain = useAskAgain();
  useEffect(() => {
    if (isLong) return undefined;
    const timer = setTimeout(() => setLong(true), long);
    return () => clearTimeout(timer);
  }, [isLong]);
  if (shape && !isLong) {
    return (
      <View style={place}>
        <LoadingShape label={message}>{shape}</LoadingShape>
      </View>
    );
  }
  if (!isLong) return <LoadingState message={message} />;
  const retry =
    askAgain &&
    (() => {
      askAgain();
      setLong(false);
    });
  return <LoadingState message={message} note={t`This takes longer than usual.`} onRetry={retry} />;
}
