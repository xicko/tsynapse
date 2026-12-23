import { availableParallelism, totalmem } from 'node:os';

const bytesPerUnit = 1.6 * 1024 ** 3;

export function capacityOf(processors = availableParallelism(), memory = totalmem()) {
  return Math.max(1, Math.min(processors, Math.round(memory / bytesPerUnit)));
}

export function gentleCapacity(capacity = capacityOf()) {
  return Math.max(1, Math.floor(capacity / 2));
}

export async function runStage(checks, { capacity, start }) {
  const waiting = [...checks];
  const running = new Set();
  let used = 0;
  while (waiting.length > 0 || running.size > 0) {
    for (const check of [...waiting]) {
      const cost = Math.min(check.cost ?? 1, capacity);
      if (used + cost > capacity) continue;
      used += cost;
      waiting.splice(waiting.indexOf(check), 1);
      const job = start(check).finally(() => {
        used -= cost;
        running.delete(job);
      });
      running.add(job);
    }
    await Promise.race(running);
  }
}
