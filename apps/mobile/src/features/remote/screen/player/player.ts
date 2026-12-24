import type { Packet } from '../packets';

export type PlayerEvents = {
  readonly onShown: () => void;
  readonly onBroken: () => void;
  readonly onSlow: () => void;
  readonly onStale: () => void;
};

export type Player = {
  readonly element: HTMLElement;
  readonly show: (packet: Packet) => void;
  readonly dispose: () => void;
};

const canDecode = () =>
  typeof VideoDecoder === 'function' && typeof EncodedVideoChunk === 'function';

export const canPlay = () => canDecode() || typeof MediaSource === 'function';

export async function createPlayer(events: PlayerEvents, avoidsDecoder: boolean): Promise<Player> {
  if (canDecode() && !avoidsDecoder) {
    const { createDecoderPlayer } = await import('./decoder-player');
    return createDecoderPlayer(events);
  }
  const { createSourcePlayer } = await import('./source-player');
  return createSourcePlayer(events);
}
