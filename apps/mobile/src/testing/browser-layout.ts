type Entry = {
  readonly target: Element;
  readonly borderBoxSize: readonly [{ readonly blockSize: number }];
};

export function layOutAt(width: number, height: number) {
  Element.prototype.scrollIntoView = () => undefined;
  Object.assign(window, { innerWidth: width, innerHeight: height });
  for (const [name, value] of [
    ['clientWidth', width],
    ['clientHeight', height],
    ['offsetWidth', width],
    ['offsetHeight', height],
  ] as const) {
    Object.defineProperty(HTMLElement.prototype, name, { configurable: true, get: () => value });
  }
  window.ResizeObserver = class {
    constructor(private readonly tell: (entries: readonly Entry[]) => void) {}
    observe(target: Element) {
      const blockSize = (target as HTMLElement).offsetHeight;
      queueMicrotask(() => this.tell([{ target, borderBoxSize: [{ blockSize }] }]));
    }
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  window.dispatchEvent(new Event('resize'));
}
