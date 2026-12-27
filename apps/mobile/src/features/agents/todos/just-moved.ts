export const doubleTap = 500;

let movedAt = 0;

export function noteMove(): void {
  movedAt = Date.now();
}

export function hasJustMoved(): boolean {
  const since = Date.now() - movedAt;
  return since >= 0 && since < doubleTap;
}
