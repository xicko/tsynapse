const { TextDecoder, TextEncoder } = require('node:util');

const drawNothing = () => undefined;
const canvasContext = new Proxy(
  {},
  { get: (values, name) => (name in values ? values[name] : drawNothing) },
);

Object.assign(globalThis, { TextDecoder, TextEncoder });
HTMLCanvasElement.prototype.getContext = () => canvasContext;
