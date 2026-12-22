import { readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { parse } from 'yaml';

export const workflowFolder = '.github/workflows';

function matcher(pattern) {
  if (/[!?+[\]]/.test(pattern)) throw new Error(`the path filter ${pattern} is not supported`);
  const parts = { '**/': '(?:.*/)?', '**': '.*', '*': '[^/]*' };
  const source = pattern
    .split(/(\*\*\/|\*\*|\*)/)
    .map((part) => parts[part] ?? RegExp.escape(part))
    .join('');
  return new RegExp(`^${source}$`);
}

export function matching(patterns, files) {
  const matchers = patterns.map(matcher);
  return files.filter((file) => matchers.some((expression) => expression.test(file)));
}

export async function readWorkflow(folder, name) {
  return parse(await readFile(join(folder, workflowFolder, name), 'utf8'));
}

export async function startsFor(folder, name, files) {
  const { paths } = (await readWorkflow(folder, name)).on.pull_request;
  return matching(paths, files).length > 0;
}
