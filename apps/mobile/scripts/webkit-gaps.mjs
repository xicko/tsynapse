const list = (since, names) => names.split(' ').map((name) => [name, since]);

export const globals = new Map([
  ...list('16.4', 'OffscreenCanvas CompressionStream DecompressionStream ElementInternals'),
  ...list('16.4', 'CSSUnitValue VideoDecoder VideoEncoder'),
  ...list('17', 'ToggleEvent CSSCounterStyleRule'),
  ...list('17.2', 'Highlight'),
  ...list('18.2', 'Float16Array'),
  ...list('18.4', 'Iterator CookieStore cookieStore'),
  ...list('26', 'URLPattern Navigation Sanitizer'),
  ...list('27.3', 'AsyncDisposableStack CloseWatcher DisposableStack SuppressedError Temporal'),
  ...list('none', 'requestIdleCallback scheduler EyeDropper'),
]);

export const statics = new Map([
  ...list('16', 'AbortSignal.timeout'),
  ...list('16.4', 'Array.fromAsync Atomics.waitAsync CSS.registerProperty'),
  ...list('17', 'URL.canParse'),
  ...list('17.2', 'CSS.highlights Error.captureStackTrace'),
  ...list('17.4', 'AbortSignal.any Map.groupBy Object.groupBy Promise.withResolvers Response.json'),
  ...list('18', 'URL.parse'),
  ...list('18.2', 'Math.f16round Promise.try RegExp.escape'),
  ...list('18.2', 'Uint8Array.fromBase64 Uint8Array.fromHex'),
  ...list('18.4', 'ClipboardItem.supports JSON.isRawJSON JSON.rawJSON'),
  ...list('26.2', 'Math.sumPrecise'),
  ...list('27.3', 'Symbol.asyncDispose Symbol.dispose'),
  ...list('none', 'Error.isError ReadableStream.from'),
]);

export const members = new Map([
  ...list('16', 'roundRect toReversed toSorted toSpliced'),
  ...list('16.4', 'adoptedStyleSheets attachInternals attributeStyleMap computedStyleMap'),
  ...list('16.4', 'exitFullscreen fullscreenElement isWellFormed requestFullscreen toWellFormed'),
  ...list('16.4', 'transferControlToOffscreen'),
  ...list('17', 'hidePopover isDisjointFrom isSubsetOf isSupersetOf showPopover'),
  ...list('17', 'symmetricDifference togglePopover'),
  ...list('17.4', 'checkVisibility transferToFixedLength'),
  ...list('18', 'getHTML startViewTransition'),
  ...list('18.2', 'setFromBase64 setFromHex toBase64 toHex'),
  ...list('26.2', 'caretPositionFromPoint getOrInsert getOrInsertComputed'),
  ...list('none', 'moveBefore setHTML'),
]);

export const iteratorSources = new Set(['entries', 'keys', 'values']);
export const iteratorMethods = new Map(
  list('18.4', 'drop every filter find flatMap forEach map reduce some take toArray'),
);

export const styleKeys = new Map([['fieldSizing', { property: 'field-sizing', since: '26.2' }]]);

export const styleTokens = [
  ['a container query of a group', '16', /^\$group-[\w-]*\w$/],
  ['color-mix() for a token with an opacity', '16.2', /^\$[\w.-]+\/\d+$/],
];

export const styles = [
  ['a container query', '16', /@container\b/],
  ['overflow: clip', '16', /overflow(?:-[xy])?\s*:\s*clip\b/],
  ['color-mix()', '16.2', /\bcolor-mix\(/],
  ['@property', '16.4', /@property\b/],
  ['nested rules', '17.2', /\{[^{}]*&[^{}]*\{/],
  ['linear()', '17.2', /\blinear\(/],
  ['text-wrap', '17.4', /\btext-wrap\b/],
  ['light-dark()', '17.5', /\blight-dark\(/],
  ['@starting-style', '17.5', /@starting-style\b/],
  [
    'backdrop-filter without its prefix',
    '18',
    /(?<!-)backdrop-filter\s*:/,
    /-webkit-backdrop-filter/,
  ],
  ['user-select without its prefix', '27.3', /(?<!-)user-select\s*:/, /-webkit-user-select/],
];

export const exceptions = [
  {
    name: 'OffscreenCanvas',
    module: /Required font metrics not supported/,
    reason: 'xterm.js catches the error and measures its font with an element instead',
  },
  {
    name: 'startViewTransition',
    module: /catch\(\w+\)\{return \w+\(\),\w+\(\),\w+\(\),null\}/,
    reason: 'react-dom catches the error and commits without the transition',
  },
  {
    name: 'requestIdleCallback',
    module: /enabled:\w+,visible:\w+,children:\w+/,
    reason: 'the Lazy component of expo-router, which none of its navigators renders',
  },
  {
    name: 'Symbol.asyncDispose',
    module: /plugin:resources\|close/,
    reason: 'the name of a method of a Tauri resource, which only "await using" would call',
  },
  {
    name: 'keys().find',
    module: /NATIVE_INTENT_FILE_REGEX/,
    reason: 'the keys of a require.context are a list',
  },
  {
    name: 'keys().filter',
    module: /'\+middleware'/,
    reason: 'the keys of a require.context are a list',
  },
  {
    name: 'VideoDecoder',
    module: /optimizeForLatency/,
    reason: 'the player of a phone screen loads this file only after it looked for the decoder',
  },
];
