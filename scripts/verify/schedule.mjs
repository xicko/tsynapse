import { availableParallelism, totalmem } from 'node:os';

const bytesPerUnit = 1.6 * 1024 ** 3;

export function capacityOf(processors = availableParallelism(), memory = totalmem()) {
  return Math.max(1, Math.min(processors, Math.round(memory / bytesPerUnit)));
}

export function gentleCapacity(capacity = capacityOf()) {
  return Math.max(1, Math.floor(capacity / 2));
}

export async function runStage(checks, { capacity, start }) {
  const costOf = ({ cost = 1 }) => Math.min(cost, capacity);
  const waiting = checks.toSorted((one, other) => costOf(other) - costOf(one));
  const running = new Set();
  let used = 0;
  while (waiting.length > 0 || running.size > 0) {
    for (const check of [...waiting]) {
      const cost = costOf(check);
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
