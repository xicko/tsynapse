const { TextDecoder, TextEncoder } = require('node:util');

const besideReactNative = { paths: [require.resolve('react-native/package.json')] };
const { Headers, Request, Response } = require(require.resolve('whatwg-fetch', besideReactNative));

const drawNothing = () => undefined;
const canvasContext = new Proxy(
  {},
  { get: (values, name) => (name in values ? values[name] : drawNothing) },
);

Object.assign(globalThis, { TextDecoder, TextEncoder, Headers, Request, Response });
globalThis.IS_REACT_ACT_ENVIRONMENT = true;
HTMLCanvasElement.prototype.getContext = () => canvasContext;
window.ResizeObserver = class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
window.IntersectionObserver = class {
  constructor(tell) {
    this.tell = tell;
  }
  observe() {
    this.tell([{ isIntersecting: true }]);
  }
  unobserve() {}
  disconnect() {}
};
window.matchMedia = (media) => ({
  media,
  matches: false,
  addListener: drawNothing,
  removeListener: drawNothing,
  addEventListener: drawNothing,
  removeEventListener: drawNothing,
});
