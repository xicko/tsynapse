type SocketHandler<Event> = ((event: Event) => void) | null;

export class FakeSocket {
  static opened: FakeSocket[] = [];

  onmessage: SocketHandler<{ readonly data: unknown }> = null;
  onclose: SocketHandler<object> = null;
  onerror: SocketHandler<object> = null;
  closed = false;

  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }

  close() {
    this.closed = true;
  }

  receive(data: unknown) {
    this.onmessage?.({ data });
  }

  receiveEvent(type: string, data?: object) {
    this.receive(JSON.stringify({ id: 'event-1', type, at: '2026-01-02T03:04:05Z', data }));
  }

  drop() {
    this.closed = true;
    this.onerror?.({});
    this.onclose?.({});
  }
}

export function lastSocket(): FakeSocket {
  const socket = FakeSocket.opened.at(-1);
  if (!socket) throw new Error('No socket was opened');
  return socket;
}
