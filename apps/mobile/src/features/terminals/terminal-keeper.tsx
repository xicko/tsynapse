import type { Terminal } from '@tsynapse/api';
import { useEffect, useEffectEvent, useState } from 'react';
import { useWindowDimensions } from 'react-native';

import { createTerminalConnection } from './connection/terminal-connection';
import { useStream, useStreamAddress } from './connection/use-stream';
import { likelySize } from './terminal-store';
import { useTerminalExists } from './terminals-queries';

type TerminalKeeperProps = {
  readonly terminalId: Terminal['id'];
  readonly onEnd: () => void;
};

export function TerminalKeeper({ terminalId, onEnd }: TerminalKeeperProps) {
  const addressOf = useStreamAddress(terminalId);
  const stillExists = useTerminalExists(terminalId);
  const window = useWindowDimensions();
  const [connection] = useState(() => {
    const kept = createTerminalConnection(addressOf, {
      stillExists,
      onReplay: () => undefined,
      onOutput: (stream, bytes) => kept.acknowledge(stream, bytes.length),
    });
    return kept;
  });
  const start = useEffectEvent(() => connection.start(likelySize(window), { takeover: false }));
  useStream(connection, onEnd);

  useEffect(() => start(), []);

  return null;
}
