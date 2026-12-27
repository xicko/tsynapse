const userTicks = 11;
const systemTicks = 12;
const known = { mqt_v_js: 'JavaScript', RenderThread: 'drawing' };

export function readThreads(text, process) {
  const threads = new Map();
  for (const line of text.split('\n')) {
    const [, id, name, rest] = /^(\d+) \((.*)\) (.+)$/.exec(line.trim()) ?? [];
    if (!rest) continue;
    const fields = rest.split(' ');
    const ticks = Number(fields[userTicks]) + Number(fields[systemTicks]);
    threads.set(id, { ticks, name: Number(id) === process ? 'main' : (known[name] ?? 'others') });
  }
  return threads;
}

export function sharesBetween(before, after, seconds) {
  const worked = { all: 0, main: 0, JavaScript: 0, drawing: 0, others: 0 };
  for (const [id, { ticks, name }] of after) {
    const more = ticks - (before.get(id)?.ticks ?? 0);
    worked[name] += more;
    worked.all += more;
  }
  return Object.fromEntries(Object.entries(worked).map(([name, ticks]) => [name, ticks / seconds]));
}

const numberIn = (pattern) => (text) => {
  const [, count] = pattern.exec(text) ?? [];
  return count === undefined ? undefined : Number(count);
};

export const readWakes = numberIn(/^voluntary_ctxt_switches:\s+(\d+)/m);
export const readFrames = numberIn(/Total frames rendered: (\d+)/);

export function readFront(text) {
  return /ResumedActivity\W.*? ([\w.]+)\/[\w.]+/.exec(text)?.[1];
}
