import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { setTimeout as sleep } from 'node:timers/promises';
import { parseArgs } from 'node:util';

import { readFrames, readFront, readThreads, readWakes, sharesBetween } from './rest/threads.mjs';

const { expo } = JSON.parse(readFileSync(new URL('../app.json', import.meta.url), 'utf8'));
const app = expo.android.package;
const inTheBack = 'in the back';
const { values } = parseArgs({
  options: {
    serial: { type: 'string' },
    pages: {
      type: 'string',
      default: `devices,notifications,agents,message,storage,settings,${inTheBack}`,
    },
    seconds: { type: 'string', default: '60' },
    settle: { type: 'string', default: '10' },
  },
});
const seconds = Number(values.seconds);
const settle = Number(values.settle);
const staysOnFor = 20;
const second = 1_000;

const chosen = values.serial ? ['-s', values.serial] : [];
const shell = (command) =>
  execFileSync('adb', [...chosen, 'shell', command], { encoding: 'utf8', timeout: 30 * second });
const frontApp = () => readFront(shell('dumpsys activity activities | grep ResumedActivity'));

async function waitAwake(length) {
  for (let left = length; left > 0; left -= staysOnFor) {
    shell('input keyevent WAKEUP');
    await sleep(Math.min(left, staysOnFor) * second);
  }
}

function open(page) {
  if (page === inTheBack) shell('input keyevent HOME');
  else shell(`am start -W -a android.intent.action.VIEW -d '${expo.scheme}://${page}' ${app}`);
}

function look(process) {
  return {
    threads: readThreads(shell(`cat /proc/${process}/task/*/stat 2>/dev/null`), process),
    wakes: readWakes(shell(`cat /proc/${process}/task/${process}/status`)),
  };
}

function mustBeWhereItWas(page) {
  const isInFront = frontApp() === app;
  if (isInFront === (page === inTheBack)) {
    throw new Error(`${page}: the app is ${isInFront ? '' : 'not '}in front, so nothing is known`);
  }
}

async function measure(page) {
  open(page);
  await waitAwake(settle);
  mustBeWhereItWas(page);
  const process = Number(shell(`pidof ${app}`));
  shell(`dumpsys gfxinfo ${app} reset > /dev/null`);
  const [before, began] = [look(process), performance.now()];
  await waitAwake(seconds);
  const [after, passed] = [look(process), (performance.now() - began) / second];
  const frames = readFrames(shell(`dumpsys gfxinfo ${app}`)) ?? 0;
  mustBeWhereItWas(page);
  return {
    ...sharesBetween(before.threads, after.threads, passed),
    wakes: (after.wakes - before.wakes) / passed,
    frames: frames / passed,
  };
}

const row = (cells) => `| ${cells.join(' | ')} |`;
const heads = [
  'Page',
  'All',
  'Main',
  'JavaScript',
  'Drawing',
  'Others',
  'Wakes a second',
  'Pictures',
];

console.log(shell(`dumpsys package ${app} | grep -m1 versionName`).trim());
console.log('Shares are in percent of one core.\n');
console.log(row(heads));
console.log(row(heads.map(() => '---')));
for (const page of values.pages.split(',')) {
  try {
    const { all, main, JavaScript, drawing, others, wakes, frames } = await measure(page);
    const shares = [all, main, JavaScript, drawing, others].map((share) => share.toFixed(1));
    console.log(row([page, ...shares, wakes.toFixed(0), frames.toFixed(1)]));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
