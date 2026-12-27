import type { Terminal } from '@tsynapse/api';
import { useEffect, useEffectEvent, useState } from 'react';

import { useContentSize } from '@/navigation/layout-store';

import { createOutputWatch } from './connection/new-output';
import { createTerminalConnection } from './connection/terminal-connection';
import { useStream, useStreamAddress } from './connection/use-stream';
import { likelySize } from './terminal-store';
import { useTerminalExists } from './terminals-queries';

type TerminalKeeperProps = {
  readonly terminalId: Terminal['id'];
  readonly onNews: () => void;
  readonly onEnd: () => void;
};

export function TerminalKeeper({ terminalId, onNews, onEnd }: TerminalKeeperProps) {
  const addressOf = useStreamAddress(terminalId);
  const stillExists = useTerminalExists(terminalId);
  const space = useContentSize();
  const [connection] = useState(() => {
    const watch = createOutputWatch(onNews);
    const kept = createTerminalConnection(addressOf, {
      stillExists,
      onReplay: (_, replay) => watch.replay(replay),
      onOutput: (stream, bytes) => {
        watch.output(bytes);
        kept.acknowledge(stream, bytes.length);
      },
    });
    return kept;
  });
  const start = useEffectEvent(() => connection.start(likelySize(space), { takeover: false }));
  useStream(connection, onEnd);

  useEffect(() => start(), []);

  return null;
}
