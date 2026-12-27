const keepsRunning = [
  'Intl',
  'Temporal',
  'cancelAnimationFrame',
  'cancelIdleCallback',
  'clearImmediate',
  'clearInterval',
  'clearTimeout',
  'hrtime',
  'nextTick',
  'performance',
  'queueMicrotask',
  'requestAnimationFrame',
  'requestIdleCallback',
  'scheduler',
  'setImmediate',
  'setInterval',
  'setTimeout',
];

beforeEach(() => jest.useFakeTimers({ doNotFake: keepsRunning }));
