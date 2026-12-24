import { joined } from './fragments';
import { readConfiguration } from './h264';
import type { Player, PlayerEvents } from './player';

const microseconds = 1000;
const mostWaiting = 30;

export function createDecoderPlayer({ onShown, onBroken, onSlow }: PlayerEvents): Player {
  const canvas = document.createElement('canvas');
  const context = canvas.getContext('2d', { alpha: false });
  let configuration: Uint8Array | undefined;
  let waitsForKey = true;
  let isGone = false;

  const decoder = new VideoDecoder({
    output: (frame) => {
      if (canvas.width !== frame.displayWidth || canvas.height !== frame.displayHeight) {
        canvas.width = frame.displayWidth;
        canvas.height = frame.displayHeight;
      }
      context?.drawImage(frame, 0, 0);
      frame.close();
      onShown();
    },
    error: () => {
      if (!isGone) onBroken();
    },
  });

  function configure(data: Uint8Array) {
    const known = readConfiguration(data);
    if (!known || decoder.state === 'closed') return;
    decoder.configure({ codec: known.codec, optimizeForLatency: true });
    configuration = data;
    waitsForKey = true;
  }

  return {
    element: canvas,
    show: (packet) => {
      if (packet.kind === 'configuration') configure(packet.data);
      if (packet.kind !== 'picture' || !configuration || decoder.state !== 'configured') return;
      const { isKey, time, data } = packet;
      if (!isKey && decoder.decodeQueueSize > mostWaiting) {
        if (!waitsForKey) onSlow();
        waitsForKey = true;
      }
      if (waitsForKey && !isKey) return;
      waitsForKey = false;
      decoder.decode(
        new EncodedVideoChunk({
          type: isKey ? 'key' : 'delta',
          timestamp: time * microseconds,
          data: isKey ? joined([configuration, data]) : data,
        }),
      );
    },
    dispose: () => {
      isGone = true;
      if (decoder.state !== 'closed') decoder.close();
    },
  };
}
