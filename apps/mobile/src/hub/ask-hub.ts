import { parseHubEvent, socketUrl } from '@tsynapse/api';

const askLimit = 4_000;

export type Answered = { readonly hubId: string | undefined };

export function askHub(address: string, signal: AbortSignal): Promise<Answered | undefined> {
  return new Promise((resolve) => {
    let socket: WebSocket | undefined;
    const timer = setTimeout(() => giveUp(), askLimit);
    const end = (answer?: Answered) => {
      clearTimeout(timer);
      signal.removeEventListener('abort', giveUp);
      const ended = socket;
      socket = undefined;
      ended?.close();
      resolve(answer);
    };
    const giveUp = () => end();
    if (signal.aborted) {
      giveUp();
      return;
    }
    signal.addEventListener('abort', giveUp);
    try {
      socket = new WebSocket(socketUrl(address, '/events'));
    } catch {
      giveUp();
      return;
    }
    socket.onerror = giveUp;
    socket.onclose = giveUp;
    socket.onmessage = ({ data }: MessageEvent<unknown>) => {
      const event = typeof data === 'string' ? parseHubEvent(data) : undefined;
      if (event?.type === 'ready') end({ hubId: event.data?.hubId });
    };
  });
}
