import { tsynapseNative, type JoinedShell } from 'tsynapse-native';

import {
  openedElsewhere,
  terminalGone,
  type TerminalLink,
} from '../connection/terminal-connection';

export const linkHere = (id: string): TerminalLink => ({
  open: (_, { onNotice, onOutput, onEnd }) => {
    let isOpen = true;
    let joined: JoinedShell | null = null;

    const join = () => {
      if (!isOpen) return;
      const { shells } = tsynapseNative;
      joined =
        shells?.join(id, {
          onOutput,
          onReplaced: () => onEnd(openedElsewhere),
          onEnded: (exitCode) => {
            if (exitCode === null) onEnd(terminalGone);
            else onNotice({ kind: 'exit', exitCode });
          },
        }) ?? null;
      if (!joined) {
        onEnd(terminalGone);
        return;
      }
      const { output, seen, isComplete, modes, skipped } = joined.replay;
      onNotice({ kind: 'replay', replay: { bytes: seen, complete: isComplete, modes, skipped } });
      onNotice({ kind: 'input', room: Number.MAX_SAFE_INTEGER });
      onOutput(output);
    };
    queueMicrotask(join);

    return {
      send: (bytes) => joined?.type(bytes),
      tell: (message) => {
        if ('acknowledged' in message) joined?.acknowledge(message.acknowledged);
        else joined?.resize(message.columns, message.rows);
      },
      close: () => {
        isOpen = false;
        joined?.leave();
      },
    };
  },
});
