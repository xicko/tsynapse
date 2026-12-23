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

export function createHost(columns = 80, rows = 24): HTMLElement {
  const host = document.createElement('div');
  document.body.replaceChildren(host);
  resizeHost(host, columns, rows);
  host.getBoundingClientRect = () => new DOMRect(0, 0, columns * cell.width, rows * cell.height);
  return host;
}
