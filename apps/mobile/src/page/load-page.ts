const key = 'page-loaded-again';
const pause = 60_000;

export function loadPage(): void {
  window.location.reload();
}

function lastTime(): number {
  try {
    return Number(window.sessionStorage.getItem(key) ?? 0);
  } catch {
    return Date.now();
  }
}

export function loadPageOnce(load = loadPage): boolean {
  if (Math.abs(Date.now() - lastTime()) < pause) return false;
  try {
    window.sessionStorage.setItem(key, String(Date.now()));
  } catch {
    return false;
  }
  load();
  return true;
}
