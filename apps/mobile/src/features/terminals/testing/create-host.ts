const cell = { width: 8, height: 16 };
const measured = 32;

function define(name: 'offsetWidth' | 'offsetHeight' | 'clientWidth' | 'clientHeight') {
  const isWidth = name.endsWith('Width');
  Object.defineProperty(HTMLElement.prototype, name, {
    configurable: true,
    get(this: HTMLElement) {
      if (this.className.includes('xterm-char-measure-element')) {
        return isWidth ? cell.width * measured : cell.height;
      }
      return Number.parseInt(isWidth ? this.style.width : this.style.height, 10) || 0;
    },
  });
}

export class FakeResizeObserver {
  static resize: () => void = () => undefined;

  constructor(callback: () => void) {
    FakeResizeObserver.resize = callback;
  }

  observe() {}

  disconnect() {
    FakeResizeObserver.resize = () => undefined;
  }
}

export function installBrowser() {
  define('offsetWidth');
  define('offsetHeight');
  define('clientWidth');
  define('clientHeight');
  const style = document.createElement('style');
  style.textContent = '* { padding: 0px; }';
  document.head.append(style);
  Object.assign(window, {
    ResizeObserver: FakeResizeObserver,
    matchMedia: () => ({
      matches: false,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
    }),
  });
}

export function resizeHost(host: HTMLElement, columns: number, rows: number) {
  host.style.width = `${columns === 0 ? 0 : columns * cell.width + 10}px`;
  host.style.height = `${rows * cell.height}px`;
  FakeResizeObserver.resize();
}

export function placeAtOrigin(element: Element, columns: number, rows: number) {
  const width = columns * cell.width;
  const height = rows * cell.height;
  const box = { x: 0, y: 0, left: 0, top: 0, right: width, bottom: height, width, height };
  element.getBoundingClientRect = () => ({ ...box, toJSON: () => box });
}

export function centreOf(column: number, row: number) {
  return { clientX: (column + 0.5) * cell.width, clientY: (row + 0.5) * cell.height };
}

export function createHost(columns = 80, rows = 24): HTMLElement {
  const host = document.createElement('div');
  document.body.replaceChildren(host);
  resizeHost(host, columns, rows);
  return host;
}
