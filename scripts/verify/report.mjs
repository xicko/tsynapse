import { readFile } from 'node:fs/promises';

const shownLines = 30;
const width = 23;

const seconds = (milliseconds) => `${(milliseconds / 1000).toFixed(1)} s`.padStart(8);

async function lastLines(log) {
  const lines = (await readFile(log, 'utf8')).trimEnd().split('\n');
  return lines.slice(-shownLines);
}

export function openReport(write) {
  const results = { passed: [], failed: [], skipped: [] };
  let isOpen = true;
  const say = (line) => isOpen && write(`${line}\n`);
  const record = (list, name) => isOpen && list.push(name);
  const detail = (lines) => lines.forEach((line) => say(`       ${line}`));

  return {
    results,
    say,
    close: () => (isOpen = false),
    pass(name, took) {
      record(results.passed, name);
      say(`PASS   ${name.padEnd(width)}${seconds(took)}`);
    },
    skip(name, reason) {
      record(results.skipped, name);
      say(`SKIP   ${name.padEnd(width)}${reason}`);
    },
    async fail(name, reasons, { took = 0, log } = {}) {
      record(results.failed, name);
      const [first, ...others] = reasons;
      const shown = log ? await lastLines(log) : [];
      say(`FAIL   ${name.padEnd(width)}${seconds(took)}  ${first}`);
      detail([...others, ...shown.map((line) => `| ${line}`)]);
      if (log) detail([`all of it: ${log}`]);
    },
  };
}

export function conclude({ passed, failed, skipped }, { stages, tree, problem }) {
  const settled = [...passed, ...failed, ...skipped];
  const open = stages
    .flat()
    .map(({ name }) => name)
    .filter((name) => !settled.includes(name));
  if (tree && !problem && failed.length === 0 && open.length === 0) {
    const without = skipped.length > 0 ? `, not needed: ${skipped.join(', ')}` : '';
    return {
      passes: true,
      line: `VERIFY PASSED for tree ${tree}: ${passed.length} checks${without}`,
    };
  }
  const reasons = [
    problem,
    failed.join(', '),
    open.length > 0 && `without a result: ${open.join(', ')}`,
  ];
  return { passes: false, line: `VERIFY FAILED: ${reasons.filter(Boolean).join('; ')}` };
}
