const lateAfter = 2_500;

type LateListener = (url: string) => void;
type MoveListener = (from: string, to: string) => void;

const lateListeners = new Set<LateListener>();
const moveListeners = new Set<MoveListener>();

const isAt = (address: string, url: string) => url.startsWith(`${address}/`);

export function reportLate(url: string): void {
  const asked = url.replace(/^ws/, 'http');
  for (const listener of [...lateListeners]) listener(asked);
}

export function expectAnswer(url: string): () => void {
  const timer = setTimeout(() => reportLate(url), lateAfter);
  return () => clearTimeout(timer);
}

export function onLate(addressNow: () => string, listener: () => void): () => void {
  const hear: LateListener = (url) => {
    if (isAt(addressNow(), url)) listener();
  };
  lateListeners.add(hear);
  return () => lateListeners.delete(hear);
}

export function tellMoved(from: string, to: string): void {
  for (const listener of [...moveListeners]) listener(from, to);
}

export function onMoved(url: string, listener: (movedUrl: string) => void): () => void {
  const hear: MoveListener = (from, to) => {
    if (isAt(from, url)) listener(`${to}${url.slice(from.length)}`);
  };
  moveListeners.add(hear);
  return () => moveListeners.delete(hear);
}

export function openSocket(url: string): WebSocket {
  const socket = new WebSocket(url);
  const stopExpecting = expectAnswer(url);
  socket.addEventListener('open', stopExpecting);
  socket.addEventListener('close', stopExpecting);
  return socket;
}
