import { parse } from '@babel/parser';
import { basename } from 'node:path';

import { scanCurly } from './scan-curly.mjs';
import { readSource, trackedFiles } from './files.mjs';

const script = /\.(ts|tsx|js|jsx|mjs|cjs)$/;
const curly = /\.(go|kt|kts|swift|rs|gradle)$/;
const hashed = /\.(ya?ml|sh|ps1|toml|py|properties)$/;
const directives = [
  /^\/\/go:(build|embed|generate|linkname|noinline)\b/,
  /^\/\/ swift-tools-version:/,
  /^\/\/\/ <reference /,
];

function lineOf(source, offset) {
  return source.slice(0, offset).split('\n').length;
}

function scriptComments(source, path) {
  const plugins = ['decorators', 'explicitResourceManagement'];
  if (/\.(tsx|jsx|js)$/.test(path)) plugins.push('jsx');
  if (/\.tsx?$/.test(path)) plugins.push('typescript');
  const tree = parse(source, { sourceType: 'unambiguous', plugins, errorRecovery: true });
  return tree.comments.map((comment) => ({
    line: comment.loc.start.line,
    text: source.slice(comment.start, comment.end),
  }));
}

function prefixedComments(source, isComment) {
  return source
    .split('\n')
    .map((text, index) => ({ line: index + 1, text: text.trim() }))
    .filter(({ text, line }) => isComment(text, line));
}

function commentsIn(path, source) {
  if (script.test(path)) return scriptComments(source, path);
  if (curly.test(path)) {
    return scanCurly(source, path).map(({ start, end }) => ({
      line: lineOf(source, start),
      text: source.slice(start, end),
    }));
  }
  if (path.endsWith('.sql')) {
    return prefixedComments(
      source,
      (text) => /^(--|\/\*)/.test(text) && !/^-- (\+goose |name: )/.test(text),
    );
  }
  const name = basename(path);
  if (hashed.test(path) || /^(Dockerfile|Makefile)/.test(name) || name === '.env.example') {
    return prefixedComments(
      source,
      (text, line) => text.startsWith('#') && !(line === 1 && text.startsWith('#!')),
    );
  }
  return [];
}

let failed = false;
for (const path of trackedFiles({ staged: process.argv.includes('--staged') })) {
  if (path === 'pnpm-lock.yaml') continue;
  const { source, generated } = readSource(path);
  if (generated) continue;
  for (const { line, text } of commentsIn(path, source)) {
    if (directives.some((pattern) => pattern.test(text))) continue;
    console.error(`${path}:${line}: ${text.split('\n')[0].slice(0, 80)}`);
    failed = true;
  }
}

if (failed) console.error('Comments are not allowed. See AGENTS.md, "Code".');
process.exit(failed ? 1 : 0);
