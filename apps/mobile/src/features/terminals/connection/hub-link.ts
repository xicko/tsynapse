import { openSocket } from '@/hub/traffic';

import { parseNotice } from './notices';
import type { TerminalLink } from './terminal-connection';

const quietLimit = 75_000;

type AddressOf = (viewing: { readonly takeover: boolean }) => string;

export const hubLink = (addressOf: AddressOf): TerminalLink => ({
  quietLimit,
  open: (viewing, { onNotice, onOutput, onEnd }) => {
    const socket = openSocket(addressOf(viewing));
    socket.binaryType = 'arraybuffer';
    socket.onclose = ({ code, reason }) => onEnd(code, reason);
    socket.onmessage = ({ data }: MessageEvent<unknown>) => {
      if (typeof data === 'string') onNotice(parseNotice(data));
      else if (data instanceof ArrayBuffer) onOutput(new Uint8Array(data));
    };
    return {
      send: (bytes) => socket.send(bytes),
      tell: (message) => socket.send(JSON.stringify(message)),
      close: () => socket.close(),
    };
  },
});
