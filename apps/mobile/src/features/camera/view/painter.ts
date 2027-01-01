import { motion } from '@tsynapse/ui/plain';

import { decodeBase64 } from '@/features/terminals/connection/bytes';

import type { PictureCommand } from './picture-types';

const usualShape = 16 / 9;

const glowSide = 24;
const glowShare = 0.15;

export type Stage = {
  readonly room: HTMLElement;
  readonly frame: HTMLElement;
  readonly canvas: HTMLCanvasElement;
  readonly glow: HTMLCanvasElement;
};

export function createPainter(
  { room, frame, canvas, glow }: Stage,
  onFit: (pixels: number) => void,
) {
  let shape = usualShape;
  let next: Uint8Array | undefined;
  let isDrawing = false;
  let turn = 0;
  let isShown = false;
  let isGone = false;

  function layOut() {
    const { clientWidth, clientHeight } = room;
    const width = Math.min(clientWidth, clientHeight * shape);
    frame.style.width = `${width}px`;
    frame.style.height = `${width / shape}px`;
    onFit(Math.max(width, width / shape) * window.devicePixelRatio);
  }

  function spread(picture: HTMLImageElement) {
    const brush = glow.getContext('2d');
    if (!brush) return;
    brush.globalAlpha = isShown ? glowShare : 1;
    brush.drawImage(picture, 0, 0, glow.width, glow.height);
  }

  function show(next: boolean) {
    isShown = next;
    canvas.style.opacity = next ? '1' : '0';
    glow.style.opacity = next ? '1' : '0';
  }

  function paint(picture: HTMLImageElement) {
    const { naturalWidth: width, naturalHeight: height } = picture;
    if (width === 0 || height === 0) return;
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
    if (shape !== width / height) {
      shape = width / height;
      layOut();
    }
    canvas.getContext('2d')?.drawImage(picture, 0, 0);
    spread(picture);
    show(true);
  }

  async function draw(bytes: Uint8Array) {
    const mine = turn;
    const address = URL.createObjectURL(new Blob([new Uint8Array(bytes)], { type: 'image/jpeg' }));
    const picture = new Image();
    picture.src = address;
    try {
      await picture.decode();
      if (!isGone && turn === mine) paint(picture);
    } catch {
      return;
    } finally {
      URL.revokeObjectURL(address);
    }
  }

  async function drawNewest() {
    isDrawing = true;
    while (next && !isGone) {
      const bytes = next;
      next = undefined;
      await draw(bytes);
    }
    isDrawing = false;
  }

  function take(bytes: Uint8Array) {
    next = bytes;
    if (!isDrawing) void drawNewest();
  }

  const watcher = new ResizeObserver(layOut);
  watcher.observe(room);
  layOut();
  glow.width = glowSide;
  glow.height = glowSide;
  for (const element of [canvas, glow]) {
    element.style.transition = `opacity ${motion.standard}ms ease-out`;
  }
  show(false);

  return {
    run: (command: PictureCommand) => {
      if (command.do === 'show') take(command.bytes);
      else if (command.do === 'read') take(decodeBase64(command.base64));
      else {
        next = undefined;
        turn += 1;
        show(false);
      }
    },
    dispose: () => {
      isGone = true;
      watcher.disconnect();
    },
  };
}
