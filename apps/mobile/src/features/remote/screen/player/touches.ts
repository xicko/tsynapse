import type { Bytes } from '@/features/terminals/connection/bytes';

import { press, scroll, touch, type Action, type Spot } from '../messages';

const pixelsPerStep = 100;
const linesPerStep = 3;
const mostFingers = 10;
const mouseFinger = 0;

export type PictureSize = { readonly width: number; readonly height: number };

type Finger = { readonly id: number; last: Spot; waits: boolean };

export function followTouches(
  surface: HTMLElement,
  sizeOf: () => PictureSize | undefined,
  send: (message: Bytes) => void,
): () => void {
  const fingers = new Map<number, Finger>();
  let scheduled = 0;

  function spotOf({ clientX, clientY }: MouseEvent): Spot | undefined {
    const size = sizeOf();
    const { left, top, width, height } = surface.getBoundingClientRect();
    if (!size || width === 0 || height === 0) return undefined;
    return {
      x: ((clientX - left) / width) * size.width,
      y: ((clientY - top) / height) * size.height,
      ...{ width: size.width, height: size.height },
    };
  }

  function tell(action: Action, { id, last }: Finger) {
    send(touch(action, id, last));
  }

  function flush() {
    scheduled = 0;
    for (const finger of fingers.values()) {
      if (finger.waits) tell('move', finger);
      finger.waits = false;
    }
  }

  function freeId(): number | undefined {
    const taken = new Set(Array.from(fingers.values(), ({ id }) => id));
    for (let id = mouseFinger; id < mostFingers; id += 1) if (!taken.has(id)) return id;
    return undefined;
  }

  function onDown(event: PointerEvent) {
    event.preventDefault();
    if (event.pointerType === 'mouse' && event.button !== 0) {
      const name = event.button === 2 ? 'back' : event.button === 1 ? 'home' : undefined;
      if (name) press(name).forEach(send);
      return;
    }
    const spot = spotOf(event);
    const id = freeId();
    if (!spot || id === undefined) return;
    surface.setPointerCapture(event.pointerId);
    const finger = { id, last: spot, waits: false };
    fingers.set(event.pointerId, finger);
    tell('down', finger);
  }

  function onMove(event: PointerEvent) {
    const finger = fingers.get(event.pointerId);
    const spot = finger && spotOf(event);
    if (!finger || !spot) return;
    finger.last = spot;
    finger.waits = true;
    scheduled ||= requestAnimationFrame(flush);
  }

  function onUp(event: PointerEvent) {
    const finger = fingers.get(event.pointerId);
    if (!finger) return;
    finger.last = spotOf(event) ?? finger.last;
    fingers.delete(event.pointerId);
    if (finger.waits) tell('move', finger);
    tell('up', finger);
  }

  function onWheel(event: WheelEvent) {
    event.preventDefault();
    const spot = spotOf(event);
    if (!spot) return;
    const unit = event.deltaMode === WheelEvent.DOM_DELTA_PIXEL ? pixelsPerStep : linesPerStep;
    send(scroll(spot, -event.deltaX / unit, -event.deltaY / unit));
  }

  const onMenu = (event: Event) => event.preventDefault();

  surface.addEventListener('pointerdown', onDown);
  surface.addEventListener('pointermove', onMove);
  surface.addEventListener('pointerup', onUp);
  surface.addEventListener('pointercancel', onUp);
  surface.addEventListener('contextmenu', onMenu);
  surface.addEventListener('wheel', onWheel, { passive: false });
  return () => {
    cancelAnimationFrame(scheduled);
    for (const finger of fingers.values()) tell('up', finger);
    fingers.clear();
    surface.removeEventListener('pointerdown', onDown);
    surface.removeEventListener('pointermove', onMove);
    surface.removeEventListener('pointerup', onUp);
    surface.removeEventListener('pointercancel', onUp);
    surface.removeEventListener('contextmenu', onMenu);
    surface.removeEventListener('wheel', onWheel);
  };
}
