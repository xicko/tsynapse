import type { Terminal } from '@tsynapse/api';
import { useEffect, useEffectEvent, useState } from 'react';

import { useContentSize } from '@/navigation/layout-store';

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
  const space = useContentSize();
  const [connection] = useState(() => {
    const kept = createTerminalConnection(addressOf, {
      stillExists,
      onReplay: () => undefined,
      onOutput: (stream, bytes) => kept.acknowledge(stream, bytes.length),
    });
    return kept;
  });
  const start = useEffectEvent(() => connection.start(likelySize(space), { takeover: false }));
  useStream(connection, onEnd);

  useEffect(() => start(), []);

  return null;
}
