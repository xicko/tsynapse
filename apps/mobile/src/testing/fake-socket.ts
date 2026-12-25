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

  private readonly settled: (() => void)[] = [];

  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }

  addEventListener(_: 'open' | 'close', listener: () => void) {
    this.settled.push(listener);
  }

  private settle() {
    for (const listener of this.settled) listener();
  }

  send(data: unknown) {
    if (this.closed) throw new Error('The socket is closed');
    this.sent.push(data);
  }

  close() {
    this.closed = true;
    this.settle();
  }

  accept() {
    this.settle();
    this.onopen?.({});
  }

  receive(data: unknown) {
    this.settle();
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
    this.settle();
    this.onclose?.({ code });
  }
}

export function lastSocket(path = '/events'): FakeSocket {
  const socket = FakeSocket.opened.findLast(({ url }) => url.includes(path));
  if (!socket) throw new Error(`No socket was opened for ${path}`);
  return socket;
}
