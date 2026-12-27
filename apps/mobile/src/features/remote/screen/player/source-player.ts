import type { Picture } from '../packets';

import { beginning, fragment } from './fragments';
import { readConfiguration, withLengths, type Configuration } from './h264';
import type { Player, PlayerEvents } from './player';

const lead = 5;
const furthest = 120;
const tail = 300;
const keptSeconds = 5;
const longestWithoutKey = 60;
const justBefore = 0.0005;
const mostWaiting = 120;

type Step = Uint8Array<ArrayBuffer> | string;
type Frame = { readonly width: number; readonly height: number };

export function createSourcePlayer({ onShown, onBroken, onSlow, onStale }: PlayerEvents): Player {
  const video = document.createElement('video');
  const source = new MediaSource();
  const address = URL.createObjectURL(source);
  const waiting: Step[] = [];
  let buffer: SourceBuffer | undefined;
  let frame: Frame | undefined;
  let configuration: Configuration | undefined;
  let waitsForKey = true;
  let sequence = 0;
  let offset = 0;
  let previous = -1;
  let keys: readonly number[] = [];
  let asksForKey = false;
  let isGone = false;

  video.muted = true;
  video.playsInline = true;
  video.autoplay = true;
  video.disablePictureInPicture = true;
  video.setAttribute('disableremoteplayback', '');

  function fail() {
    if (!isGone) onBroken();
  }

  function play() {
    video.play().catch((error: unknown) => {
      if (!(error instanceof DOMException && error.name === 'AbortError')) fail();
    });
  }

  function trim(open: SourceBuffer): boolean {
    const now = video.currentTime;
    const start = open.buffered.length > 0 ? open.buffered.start(0) : now;
    const key = keys.findLast((at) => at <= now - keptSeconds);
    if (key !== undefined && key - start > keptSeconds) {
      keys = keys.filter((at) => at >= key);
      open.remove(0, key - justBefore);
      return true;
    }
    if (now - start > longestWithoutKey && !asksForKey) {
      asksForKey = true;
      onStale();
    }
    return false;
  }

  function take(step: Step) {
    if (typeof step !== 'string') buffer?.appendBuffer(step);
    else if (buffer) buffer.changeType(step);
    else openBuffer(step);
  }

  function openBuffer(type: string) {
    source.duration = Infinity;
    buffer = source.addSourceBuffer(type);
    buffer.mode = 'segments';
    buffer.addEventListener('updateend', pump);
    buffer.addEventListener('error', fail);
  }

  function pump() {
    try {
      while (waiting.length > 0 && source.readyState === 'open' && !buffer?.updating) {
        if (buffer && trim(buffer)) return;
        const step = waiting.shift();
        if (step !== undefined) take(step);
      }
    } catch {
      fail();
    }
  }

  function configure(next: Configuration) {
    if (next.codec !== configuration?.codec) waiting.push(`video/mp4; codecs="${next.codec}"`);
    configuration = next;
    waitsForKey = true;
  }

  function skipToTheNextKey() {
    if (!waitsForKey) onSlow();
    waitsForKey = true;
    const kept = waiting.filter((step) => typeof step === 'string');
    waiting.splice(0, waiting.length, ...kept);
  }

  function placeOf(time: number): number {
    const now = video.currentTime * 1000;
    let at = time + offset;
    if (at < now + lead || at > now + furthest) at = now + lead;
    at = Math.round(Math.max(at, previous + 1));
    offset = at - time;
    previous = at;
    return at;
  }

  function add({ data, isKey, time }: Picture) {
    if (!configuration || !frame) return;
    if (waiting.length > mostWaiting) skipToTheNextKey();
    if (waitsForKey && !isKey) return;
    if (waitsForKey) waiting.push(beginning(configuration, frame.width, frame.height));
    waitsForKey = false;
    sequence += 1;
    const at = placeOf(time);
    if (isKey) {
      keys = [...keys, at / 1000];
      asksForKey = false;
    }
    waiting.push(fragment(sequence, { data: withLengths(data), at, duration: tail, isKey }));
    pump();
    if (video.paused) play();
  }

  source.addEventListener('sourceopen', pump);
  video.addEventListener('loadeddata', onShown);
  video.addEventListener('error', fail);
  video.src = address;

  return {
    element: video,
    show: (packet) => {
      if (packet.kind === 'size') frame = packet;
      else if (packet.kind === 'picture') add(packet);
      else {
        const next = readConfiguration(packet.data);
        if (next) configure(next);
      }
    },
    dispose: () => {
      isGone = true;
      video.removeAttribute('src');
      video.load();
      URL.revokeObjectURL(address);
    },
  };
}
