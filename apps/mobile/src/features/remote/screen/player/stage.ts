import { motion } from '@tsynapse/ui/plain';

import { decodeBase64, encodeBase64, type Bytes } from '@/features/terminals/connection/bytes';

import { readPacket, type Packet } from '../packets';

import { canPlay, createPlayer, type Player } from './player';
import type { PlayerCommand, PlayerSettings, PlayerViewEvents } from './player-types';
import { followTouches, type PictureSize } from './touches';
import { followTyping } from './typing';

const sameShape = 0.02;
const usualShape = 9 / 20;

const pictureStyle = {
  position: 'absolute',
  inset: '0',
  width: '100%',
  height: '100%',
  objectFit: 'fill',
  pointerEvents: 'none',
  opacity: '0',
  transition: `opacity ${motion.standard}ms ease-out`,
} as const satisfies Partial<CSSStyleDeclaration>;

export function createStage(
  host: HTMLElement,
  frame: HTMLElement,
  settings: PlayerSettings,
  events: PlayerViewEvents,
) {
  let player: Player | undefined;
  let size: PictureSize | undefined;
  let shape = usualShape;
  let configuration: Packet | undefined;
  let waiting: Packet[] = [];
  let decoderBroke = false;
  let isShown = false;
  let isUnable = false;
  let isGone = false;

  const send = (message: Bytes) => events.onMessage(encodeBase64(message));

  function layOut() {
    const { clientWidth, clientHeight } = host;
    const width = Math.min(clientWidth, clientHeight * shape);
    frame.style.width = `${width}px`;
    frame.style.height = `${width / shape}px`;
    events.onFit(Math.max(width, width / shape) * window.devicePixelRatio);
  }

  function resize(next: PictureSize) {
    size = next;
    const nextShape = next.width / next.height;
    if (Math.abs(nextShape / shape - 1) < sameShape) return;
    shape = nextShape;
    layOut();
  }

  function onShown() {
    if (isShown || isGone) return;
    isShown = true;
    if (player) player.element.style.opacity = '1';
    events.onShown();
  }

  function giveUp() {
    isUnable = true;
    waiting = [];
    events.onUnable();
  }

  async function open() {
    if (!canPlay()) {
      giveUp();
      return;
    }
    const opened = await createPlayer(
      { onShown, onBroken, onSlow: events.onSlow, onStale: events.onFresh },
      decoderBroke,
    );
    if (isGone) {
      opened.dispose();
      return;
    }
    player = opened;
    Object.assign(opened.element.style, pictureStyle);
    opened.element.setAttribute('aria-hidden', 'true');
    frame.append(opened.element);
    const kept = waiting;
    waiting = [];
    kept.forEach(opened.show);
  }

  function onBroken() {
    if (isGone) return;
    player?.dispose();
    player?.element.remove();
    player = undefined;
    if (decoderBroke && !isShown) {
      giveUp();
      return;
    }
    decoderBroke = true;
    isShown = false;
    waiting = [];
    if (size) waiting.push({ kind: 'size', ...size });
    if (configuration) waiting.push(configuration);
    void open().then(events.onFresh);
  }

  function show(bytes: Uint8Array) {
    if (isUnable) return;
    const packet = readPacket(bytes);
    if (!packet) return;
    if (packet.kind === 'size') resize(packet);
    if (packet.kind === 'configuration') configuration = packet;
    if (player) player.show(packet);
    else waiting.push(packet);
  }

  const watcher = new ResizeObserver(layOut);
  watcher.observe(host);
  layOut();
  const typing = followTyping(frame, settings.label, send);
  const stopTouches = followTouches(frame, () => size, send);
  const focus = () => typing.field.focus({ preventScroll: true });
  const onPress = () => {
    if (!settings.touch) focus();
  };
  frame.addEventListener('pointerup', onPress);
  void open();

  return {
    run: (command: PlayerCommand) => {
      if (command.do === 'show') show(command.bytes);
      else if (command.do === 'read') show(decodeBase64(command.base64));
      else if (command.do === 'focus') focus();
      else typing.field.blur();
    },
    dispose: () => {
      isGone = true;
      watcher.disconnect();
      stopTouches();
      frame.removeEventListener('pointerup', onPress);
      typing.stop();
      player?.dispose();
      player?.element.remove();
    },
  };
}
