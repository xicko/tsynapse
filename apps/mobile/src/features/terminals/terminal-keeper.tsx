import { useEffect, useEffectEvent, useState } from 'react';

import { useContentSize } from '@/navigation/layout-store';

import { createOutputWatch } from './connection/new-output';
import { createTerminalConnection } from './connection/terminal-connection';
import { useStream, useTerminalLink } from './connection/use-stream';
import type { OpenTerminal } from './here/shells-here';
import { likelySize } from './terminal-store';
import { useTerminalExists } from './terminals-queries';

type TerminalKeeperProps = {
  readonly terminal: OpenTerminal;
  readonly onNews: () => void;
  readonly onEnd: () => void;
};

export function TerminalKeeper({ terminal, onNews, onEnd }: TerminalKeeperProps) {
  const link = useTerminalLink(terminal);
  const stillExists = useTerminalExists(terminal);
  const space = useContentSize();
  const [connection] = useState(() => {
    const watch = createOutputWatch(onNews);
    const kept = createTerminalConnection(link, {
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
  useStream(terminal, connection, onEnd);

  useEffect(() => start(), []);

  return null;
}
