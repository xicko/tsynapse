type SocketHandler<Event> = ((event: Event) => void) | null;

export class FakeSocket {
  static opened: FakeSocket[] = [];

  onopen: SocketHandler<object> = null;
  onmessage: SocketHandler<{ readonly data: unknown }> = null;
  onclose: SocketHandler<{ readonly code?: number }> = null;
  onerror: SocketHandler<object> = null;
  binaryType = 'blob';
  readonly sent: unknown[] = [];
  closed = false;

  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }

  send(data: unknown) {
    if (this.closed) throw new Error('The socket is closed');
    this.sent.push(data);
  }

  close() {
    this.closed = true;
  }

  accept() {
    this.onopen?.({});
  }

  receive(data: unknown) {
    this.onmessage?.({ data });
  }

  receiveEvent(type: string, data?: object) {
    this.receive(JSON.stringify({ id: 'event-1', type, at: '2026-01-02T03:04:05Z', data }));
  }

  drop() {
    this.onerror?.({});
    this.end(1006);
  }

  end(code: number) {
    this.closed = true;
    this.onclose?.({ code });
  }
}

export function lastSocket(path = '/events'): FakeSocket {
  const socket = FakeSocket.opened.findLast(({ url }) => url.includes(path));
  if (!socket) throw new Error(`No socket was opened for ${path}`);
  return socket;
}
