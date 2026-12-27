import { LoadingState } from '@tsynapse/ui';
import { useEffect, useState } from 'react';

const long = 8_000;

export function WaitingState({ message }: { readonly message: string }) {
  const [isLong, setLong] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setLong(true), long);
    return () => clearTimeout(timer);
  }, []);
  return (
    <LoadingState message={message} note={isLong ? 'The hub takes long to answer.' : undefined} />
  );
}
