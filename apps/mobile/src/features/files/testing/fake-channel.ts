type Listener = (event: { readonly data: unknown }) => void;

const deliveryTime = 1;

export class FakeChannel {
  private static readonly channels = new Set<FakeChannel>();

  onmessage: Listener | null = null;

  constructor(readonly name: string) {
    FakeChannel.channels.add(this);
  }

  postMessage(data: unknown): void {
    for (const other of FakeChannel.channels) {
      if (other !== this && other.name === this.name) {
        setTimeout(() => other.receive(structuredClone(data)), deliveryTime);
      }
    }
  }

  close(): void {
    FakeChannel.channels.delete(this);
  }

  private receive(data: unknown): void {
    if (FakeChannel.channels.has(this)) this.onmessage?.({ data });
  }
}
