const stopped = () => new DOMException('The transfer was stopped.', 'AbortError');

export function throwIfAborted(signal: AbortSignal): void {
  if (signal.aborted) throw stopped();
}

export async function endedWithin<Result>(
  signal: AbortSignal,
  limit: number,
  work: (signal: AbortSignal) => Promise<Result>,
): Promise<Result> {
  throwIfAborted(signal);
  return new Promise((resolve, reject) => {
    const controller = new AbortController();
    const end = () => {
      release();
      controller.abort();
      reject(stopped());
    };
    const timer = setTimeout(end, limit);
    const release = () => {
      clearTimeout(timer);
      signal.removeEventListener('abort', end);
    };
    signal.addEventListener('abort', end);
    work(controller.signal).finally(release).then(resolve, reject);
  });
}
