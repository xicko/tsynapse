type Change = readonly [start: number, deleteCount?: number, ...added: unknown[]];

export function toSpliced(this: readonly unknown[], ...change: Change): unknown[] {
  const copy = [...this];
  copy.splice(...(change as [number, number, ...unknown[]]));
  return copy;
}

if (!('toSpliced' in Array.prototype)) {
  Object.defineProperty(Array.prototype, 'toSpliced', {
    value: toSpliced,
    writable: true,
    configurable: true,
  });
}
