const { TextDecoder, TextEncoder } = require('node:util');

const drawNothing = () => undefined;
const canvasContext = new Proxy(
  {},
  { get: (values, name) => (name in values ? values[name] : drawNothing) },
);

Object.assign(globalThis, { TextDecoder, TextEncoder, IS_REACT_ACT_ENVIRONMENT: true });
HTMLCanvasElement.prototype.getContext = () => canvasContext;
window.matchMedia = (media) => ({
  media,
  matches: false,
  addListener: drawNothing,
  removeListener: drawNothing,
  addEventListener: drawNothing,
  removeEventListener: drawNothing,
});
