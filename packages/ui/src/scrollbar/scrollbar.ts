import { motion } from '../theme/motion';
import { axesOf, hiddenLength, isMirrored, sides, type Axis } from './axes';
import { besideEnds, thickness } from './look';

const shortest = 32;
const staysFor = 900;
const pageShare = 0.9;
const pixelsPerLine = 16;
const events = ['mousedown', 'mouseup', 'click', 'dblclick', 'contextmenu'];

export type Scrollbar = {
  readonly track: HTMLElement;
  readonly draw: () => void;
  readonly hold: () => void;
  readonly rest: () => void;
  readonly remove: () => void;
};

const pixels = (length: number) => `${length}px`;
const isCalm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

function keepInside(event: Event): void {
  event.stopPropagation();
  event.preventDefault();
}

function drawTrack(node: HTMLElement, axis: Axis, track: HTMLElement): number {
  const { size, seen } = sides[axis];
  const corner = axesOf(node).length > 1 ? thickness : 0;
  const room = Math.max(0, node[seen] - 2 * besideEnds - corner);
  const across = { x: besideEnds, y: node.clientWidth - thickness }[axis];
  const down = { x: node.clientHeight - thickness, y: besideEnds }[axis];
  track.style.left = pixels(node.offsetLeft + node.clientLeft + across);
  track.style.top = pixels(node.offsetTop + node.clientTop + down);
  track.style[size] = pixels(room);
  return room;
}

function handleLikeContent(node: HTMLElement, event: WheelEvent): boolean {
  let handled = false;
  const takeOver = (copy: Event) => {
    handled = copy.defaultPrevented;
    copy.preventDefault();
  };
  window.addEventListener(event.type, takeOver, { passive: false });
  (node.firstElementChild ?? node).dispatchEvent(new WheelEvent(event.type, event));
  window.removeEventListener(event.type, takeOver);
  return handled;
}

function passOnWheel(node: HTMLElement, event: WheelEvent): void {
  event.stopPropagation();
  if (handleLikeContent(node, event)) {
    event.preventDefault();
    return;
  }
  const { scrollLeft, scrollTop } = node;
  const unit = event.deltaMode === WheelEvent.DOM_DELTA_PIXEL ? 1 : pixelsPerLine;
  node.scrollBy(event.deltaX * unit, event.deltaY * unit);
  if (node.scrollLeft !== scrollLeft || node.scrollTop !== scrollTop) event.preventDefault();
}

export function createScrollbar(node: HTMLElement, axis: Axis, onRemoved: () => void): Scrollbar {
  const { start, size, seen, at, pointer } = sides[axis];
  const mirrored = isMirrored(node, axis);
  const track = document.createElement('div');
  const thumb = document.createElement('div');
  let timer: ReturnType<typeof setTimeout> | undefined;
  let room = 0;
  let length = 0;
  let place = 0;
  let grip: number | undefined;
  let held = false;

  function draw() {
    const hidden = hiddenLength(node, axis);
    const share = hidden === 0 ? 0 : Math.min(1, Math.max(0, node[at] / hidden));
    length = Math.max(Math.min(shortest, room / 2), (room * node[seen]) / (node[seen] + hidden));
    place = (mirrored ? 1 - share : share) * (room - length);
    thumb.style[size] = pixels(length);
    thumb.style.transform = `translate${axis.toUpperCase()}(${pixels(place)})`;
  }

  function fit() {
    if (!node.isConnected || !axesOf(node).includes(axis)) {
      remove();
      return;
    }
    room = drawTrack(node, axis, track);
    draw();
  }

  const fitting = new ResizeObserver(fit);

  function remove() {
    clearTimeout(timer);
    fitting.disconnect();
    track.remove();
    onRemoved();
  }

  function leave() {
    track.dataset.leaves = '';
    timer = setTimeout(remove, isCalm() ? 0 : motion.relaxed);
  }

  function stay() {
    clearTimeout(timer);
    delete track.dataset.leaves;
  }

  function rest() {
    held = false;
    stay();
    if (grip === undefined) timer = setTimeout(leave, staysFor);
  }

  const placeOf = (event: PointerEvent) => event[pointer] - track.getBoundingClientRect()[start];

  function turnPage(direction: number) {
    const distance = direction * (mirrored ? -1 : 1) * node[seen] * pageShare;
    node.scrollBy({ [start]: distance, behavior: isCalm() ? 'auto' : 'smooth' });
  }

  function grab(event: PointerEvent) {
    event.stopPropagation();
    if (event.button !== 0) return;
    const pressed = placeOf(event);
    if (pressed < place) turnPage(-1);
    else if (pressed > place + length) turnPage(1);
    else {
      grip = pressed - place;
      track.dataset.held = '';
      track.setPointerCapture(event.pointerId);
      stay();
    }
  }

  function drag(event: PointerEvent) {
    if (grip === undefined || room === length) return;
    const share = (placeOf(event) - grip) / (room - length);
    node[at] = (mirrored ? 1 - share : share) * hiddenLength(node, axis);
  }

  function letGo() {
    grip = undefined;
    delete track.dataset.held;
    if (!held) rest();
  }

  track.dataset.scrollbar = axis;
  track.setAttribute('aria-hidden', 'true');
  track.append(thumb);
  track.addEventListener('pointerdown', grab);
  track.addEventListener('pointermove', drag);
  track.addEventListener('lostpointercapture', letGo);
  track.addEventListener('wheel', (event) => passOnWheel(node, event), { passive: false });
  for (const name of events) track.addEventListener(name, keepInside);

  node.parentElement?.append(track);
  fit();
  fitting.observe(node);
  if (node.firstElementChild) fitting.observe(node.firstElementChild);

  return {
    track,
    draw,
    rest,
    remove,
    hold: () => {
      held = true;
      stay();
    },
  };
}
