import { LoadingState } from '@tsynapse/ui';
import { LoadingShape } from '@tsynapse/ui/show/skeleton';
import { useEffect, useState, type ReactElement } from 'react';
import { View } from 'react-native';

const long = 8_000;
const place = { flex: 1, minHeight: 0, overflow: 'hidden' } as const;

type WaitingStateProps = { readonly message: string; readonly shape?: ReactElement | undefined };

export function WaitingState({ message, shape }: WaitingStateProps) {
  const [isLong, setLong] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setLong(true), long);
    return () => clearTimeout(timer);
  }, []);
  if (shape && !isLong) {
    return (
      <View style={place}>
        <LoadingShape label={message}>{shape}</LoadingShape>
      </View>
    );
  }
  return (
    <LoadingState message={message} note={isLong ? 'The hub takes long to answer.' : undefined} />
  );
}
