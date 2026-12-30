import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(process.argv[2] ?? 'dist');
const textFiles = /\.(html|js|css|json|map)$/;
const servedPaths = /["'(](\/(?:_expo|assets)\/[^"'()\s?#]+\.\w+|\/favicon\.ico)/g;
const icon = /viewBox:\s*["']0 0 24 24["']/g;
const mostIcons = 1000;
const privateValues = [
  ['a tailnet address', /\b100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d{1,3}\.\d{1,3}\b/],
  ['a tailnet name', /\b[\w-]+\.ts\.net\b/],
  ['a path on the build computer', /(?:\/Users|\/home|C:\\\\Users)[\\/][\w.-]+[\\/]/],
];

function read(path) {
  return readFileSync(join(root, path), 'utf8');
}

function findProblems() {
  if (!existsSync(join(root, 'index.html'))) return [`${root} has no index.html`];
  const problems = [];
  let icons = 0;
  const files = readdirSync(root, { recursive: true }).filter((path) => textFiles.test(path));
  for (const path of files) {
    const text = read(path);
    if (path.endsWith('.js')) icons += text.match(icon)?.length ?? 0;
    for (const [, served] of text.matchAll(servedPaths)) {
      if (!existsSync(join(root, served)))
        problems.push(`${path} needs ${served}, which is missing`);
    }
    for (const [name, pattern] of privateValues) {
      const found = pattern.exec(text);
      if (found) problems.push(`${path} contains ${name}: ${found[0]}`);
    }
  }
  if (icons > mostIcons) {
    problems.push(
      `the scripts contain ${icons} icons, so the plugin in babel.config.js did not work`,
    );
  }
  if (!/<script[^>]+src="\/_expo\//.test(read('index.html'))) {
    problems.push('index.html loads no script');
  }
  return problems;
}

const problems = findProblems();
for (const problem of problems) console.error(problem);
process.exit(problems.length > 0 ? 1 : 0);
