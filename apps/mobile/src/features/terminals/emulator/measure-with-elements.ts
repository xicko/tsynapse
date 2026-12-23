export function measureWithElements() {
  Reflect.deleteProperty(globalThis, 'OffscreenCanvas');
}
