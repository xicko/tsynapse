import { axesOf, type Axis } from './axes';
import { createScrollbar, type Scrollbar } from './scrollbar';

const nearby = 24;
const inputLasts = 600;
const inputs = ['wheel', 'touchmove', 'keydown', 'pointerdown'];

function isNear(node: HTMLElement, axis: Axis, { clientX, clientY }: PointerEvent): boolean {
  const { right, bottom } = node.getBoundingClientRect();
  return Math.abs(axis === 'x' ? bottom - clientY : right - clientX) <= nearby;
}

export function watchScrolling(): () => void {
  const scrollbars = { x: new Map<HTMLElement, Scrollbar>(), y: new Map<HTMLElement, Scrollbar>() };
  const nodes = new WeakMap<Element, HTMLElement>();
  const listening = new AbortController();
  let held = new Set<Scrollbar>();
  let lastInput = -Infinity;
  let pointer: PointerEvent | undefined;
  let frame = 0;

  function scrollbarOf(node: HTMLElement, axis: Axis): Scrollbar {
    const known = scrollbars[axis].get(node);
    if (known) return known;
    const created = createScrollbar(node, axis, () => {
      if (scrollbars[axis].get(node) === created) scrollbars[axis].delete(node);
    });
    scrollbars[axis].set(node, created);
    nodes.set(created.track, node);
    return created;
  }

  function onInput() {
    lastInput = performance.now();
  }

  function onScroll({ target }: Event) {
    if (!(target instanceof HTMLElement)) return;
    scrollbars.x.get(target)?.draw();
    scrollbars.y.get(target)?.draw();
    if (performance.now() - lastInput > inputLasts) return;
    for (const axis of axesOf(target)) {
      const scrollbar = scrollbarOf(target, axis);
      if (!held.has(scrollbar)) scrollbar.rest();
    }
  }

  function hold(near: Set<Scrollbar>) {
    for (const scrollbar of held) if (!near.has(scrollbar)) scrollbar.rest();
    for (const scrollbar of near) scrollbar.hold();
    held = near;
  }

  function look() {
    frame = 0;
    if (!pointer || !(pointer.target instanceof Element)) return;
    const near = new Set<Scrollbar>();
    let node: Element | null = nodes.get(pointer.target) ?? pointer.target;
    for (; node; node = node.parentElement) {
      if (!(node instanceof HTMLElement)) continue;
      for (const axis of axesOf(node)) {
        if (isNear(node, axis, pointer)) near.add(scrollbarOf(node, axis));
      }
    }
    hold(near);
  }

  function onPointerMove(event: PointerEvent) {
    if (event.pointerType === 'touch') return;
    if (event.buttons !== 0) {
      onInput();
      return;
    }
    pointer = event;
    frame ||= requestAnimationFrame(look);
  }

  const quietly = { capture: true, passive: true, signal: listening.signal };
  for (const name of inputs) document.addEventListener(name, onInput, quietly);
  document.addEventListener('scroll', onScroll, quietly);
  document.addEventListener('pointermove', onPointerMove, quietly);
  document.documentElement.addEventListener('pointerleave', () => hold(new Set()), {
    signal: listening.signal,
  });

  return () => {
    listening.abort();
    cancelAnimationFrame(frame);
    for (const { remove } of [...scrollbars.x.values(), ...scrollbars.y.values()]) remove();
  };
}
