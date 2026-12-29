import type { Terminal } from '@xterm/xterm';

import { extendTo, selectSpan, wordAt, type Position, type Span } from './selection';

const longPress = 450;
const slack = 8;
const recentMoves = 100;
const slowest = 0.05;
const fastest = 4;
const slowdown = 0.996;
const longestFrame = 50;

type Point = { readonly x: number; readonly y: number };
type Move = Point & { readonly at: number };
type Gesture =
  | { readonly kind: 'pressed'; readonly start: Point }
  | { readonly kind: 'scrolling'; readonly moves: Move[] }
  | { readonly kind: 'selecting'; readonly word: Span }
  | { readonly kind: 'ignored' };

const isCalm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

const isFar = (from: Point, to: Point) => Math.hypot(to.x - from.x, to.y - from.y) > slack;

function pointOf(event: TouchEvent): Point | undefined {
  const [touch] = event.touches;
  return touch && event.touches.length === 1 ? { x: touch.clientX, y: touch.clientY } : undefined;
}

function velocityOf(moves: readonly Move[], now: number): number {
  const recent = moves.filter(({ at }) => now - at <= recentMoves);
  const [first] = recent;
  const last = recent.at(-1);
  if (!first || !last || last.at === first.at) return 0;
  const velocity = (last.y - first.y) / (last.at - first.at);
  return Math.max(-fastest, Math.min(fastest, velocity));
}

export function attachTouch(
  host: HTMLElement,
  terminal: Terminal,
  onSelected: () => void,
): () => void {
  const listening = new AbortController();
  const options = { passive: false, capture: true, signal: listening.signal };
  let gesture: Gesture = { kind: 'ignored' };
  let timer: ReturnType<typeof setTimeout> | undefined;
  let frame = 0;
  let rest = 0;

  const screen = () => (host.querySelector('.xterm-screen') ?? host).getBoundingClientRect();

  function positionAt({ x, y }: Point): Position {
    const { left, top, width, height } = screen();
    const column = Math.floor(((x - left) / width) * terminal.cols);
    const row = Math.floor(((y - top) / height) * terminal.rows);
    return {
      column: Math.max(0, Math.min(terminal.cols - 1, column)),
      row: Math.max(0, Math.min(terminal.rows - 1, row)) + terminal.buffer.active.viewportY,
    };
  }

  function turnWheel(direction: number, { x, y }: Point) {
    terminal.element?.dispatchEvent(
      new WheelEvent('wheel', {
        deltaY: direction,
        deltaMode: WheelEvent.DOM_DELTA_LINE,
        clientX: x,
        clientY: y,
        bubbles: true,
        cancelable: true,
      }),
    );
  }

  function scrollBy(pixels: number, at: Point) {
    const lineHeight = screen().height / terminal.rows;
    if (!(lineHeight > 0)) return;
    rest += pixels / lineHeight;
    const lines = Math.trunc(rest);
    rest -= lines;
    if (lines === 0) return;
    const isPlain =
      terminal.buffer.active.type === 'normal' && terminal.modes.mouseTrackingMode === 'none';
    if (isPlain) terminal.scrollLines(-lines);
    else for (let line = 0; line < Math.abs(lines); line += 1) turnWheel(-Math.sign(lines), at);
  }

  function glide(speed: number, at: Point) {
    let velocity = speed;
    let last = performance.now();
    const step = (now: number) => {
      const elapsed = Math.min(longestFrame, now - last);
      last = now;
      scrollBy(velocity * elapsed, at);
      velocity *= slowdown ** elapsed;
      frame = Math.abs(velocity) > slowest ? requestAnimationFrame(step) : 0;
    };
    frame = requestAnimationFrame(step);
  }

  function stop() {
    clearTimeout(timer);
    cancelAnimationFrame(frame);
    frame = 0;
  }

  function select(span: Span) {
    selectSpan(terminal, span);
    onSelected();
  }

  function onStart(event: TouchEvent) {
    const wasGliding = frame !== 0;
    stop();
    rest = 0;
    const start = pointOf(event);
    if (!start || wasGliding) {
      gesture = { kind: 'ignored' };
      if (wasGliding) event.preventDefault();
      return;
    }
    gesture = { kind: 'pressed', start };
    timer = setTimeout(() => {
      const word = wordAt(terminal, positionAt(start));
      gesture = { kind: 'selecting', word };
      select(word);
    }, longPress);
  }

  function onMove(event: TouchEvent) {
    const point = pointOf(event);
    if (!point) {
      stop();
      gesture = { kind: 'ignored' };
      return;
    }
    if (gesture.kind === 'pressed' && isFar(gesture.start, point)) {
      stop();
      gesture = { kind: 'scrolling', moves: [{ ...gesture.start, at: event.timeStamp }] };
    }
    if (gesture.kind === 'scrolling') {
      const last = gesture.moves.at(-1);
      scrollBy(point.y - (last?.y ?? point.y), point);
      gesture.moves.push({ ...point, at: event.timeStamp });
    }
    if (gesture.kind === 'selecting') {
      select(extendTo(terminal, gesture.word, positionAt(point)));
    }
    if (gesture.kind !== 'pressed') event.preventDefault();
  }

  function onEnd(event: TouchEvent) {
    stop();
    if (gesture.kind === 'scrolling') {
      const velocity = velocityOf(gesture.moves, event.timeStamp);
      const last = gesture.moves.at(-1);
      const glides = event.type === 'touchend' && Math.abs(velocity) > slowest && !isCalm();
      if (last && glides) glide(velocity, last);
    }
    if (gesture.kind !== 'pressed') event.preventDefault();
    gesture = { kind: 'ignored' };
  }

  function onContextMenu(event: Event) {
    if (gesture.kind === 'ignored') return;
    event.preventDefault();
    event.stopPropagation();
  }

  host.addEventListener('contextmenu', onContextMenu, options);
  host.addEventListener('touchstart', onStart, options);
  host.addEventListener('touchmove', onMove, options);
  host.addEventListener('touchend', onEnd, options);
  host.addEventListener('touchcancel', onEnd, options);
  return () => {
    stop();
    listening.abort();
  };
}
