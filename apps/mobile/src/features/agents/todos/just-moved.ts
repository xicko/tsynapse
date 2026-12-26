export const doubleTap = 500;

let movedAt = 0;

export function noteMove(): void {
  movedAt = Date.now();
}

export const hasJustMoved = (): boolean => Date.now() - movedAt < doubleTap;
