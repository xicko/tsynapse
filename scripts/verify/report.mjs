import { readFile } from 'node:fs/promises';

const shownLines = 30;
const width = 23;

const seconds = (milliseconds) => `${(milliseconds / 1000).toFixed(1)} s`.padStart(8);

async function lastLines(log) {
  const lines = (await readFile(log, 'utf8')).trimEnd().split('\n');
  return lines.slice(-shownLines);
}

export function openReport(write) {
  const results = { passed: [], failed: [], skipped: [], untouched: [], byChance: [] };
  let isOpen = true;
  const say = (line) => isOpen && write(`${line}\n`);
  const record = (list, name) => isOpen && list.push(name);
  const detail = (lines) => lines.forEach((line) => say(`       ${line}`));

  return {
    results,
    say,
    close: () => (isOpen = false),
    pass(name, took, byChance = []) {
      record(results.passed, name);
      say(`PASS   ${name.padEnd(width)}${seconds(took)}`);
      detail(byChance.map((test) => `failed by chance and passed alone: ${test}`));
      for (const test of byChance) record(results.byChance, test);
    },
    skip(name, reason, isUntouched = false) {
      record(isUntouched ? results.untouched : results.skipped, name);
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

const nameOf = ({ quick, onlyStatic }) => {
  if (onlyStatic) return 'STATIC CHECK';
  return quick ? 'QUICK CHECK' : 'VERIFY';
};

export function conclude({ passed, failed, skipped, untouched, byChance }, options) {
  const { stages, quick, tree, problem } = options;
  const name = nameOf(options);
  const settled = [...passed, ...failed, ...skipped, ...untouched];
  const open = stages
    .flat()
    .map(({ name }) => name)
    .filter((name) => !settled.includes(name));
  if (tree && !problem && failed.length === 0 && open.length === 0) {
    const notes = [
      `${passed.length} checks`,
      skipped.length > 0 && `${quick ? 'left out' : 'not needed'}: ${skipped.join(', ')}`,
      byChance.length > 0 && `failed by chance: ${byChance.join(', ')}`,
    ];
    return {
      passes: true,
      line: `${name} PASSED for tree ${tree}: ${notes.filter(Boolean).join(', ')}`,
    };
  }
  const reasons = [
    problem,
    failed.join(', '),
    open.length > 0 && `without a result: ${open.join(', ')}`,
  ];
  return { passes: false, line: `${name} FAILED: ${reasons.filter(Boolean).join('; ')}` };
}
