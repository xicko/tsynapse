import { parse } from '@babel/parser';
import { basename } from 'node:path';

import { scanCurly } from './scan-curly.mjs';

const script = /\.(ts|tsx|js|jsx|mjs|cjs)$/;
const curly = /\.(go|kt|kts|swift|rs|gradle)$/;
const markup = /\.(xml|html|svg|plist)$/;
const hashed = /\.(ya?ml|sh|ps1|toml|py|properties|prop|podspec)$/;
const hashedNames =
  /^(Dockerfile|Makefile|CODEOWNERS|\.env\.example|\.editorconfig|\.(git|prettier|gitleaks|docker)ignore)/;
const quoted = /"(?:\\.|[^"\\])*"|'[^']*'/g;
const directives = [
  /^\/\/go:(build|embed|generate|linkname|noinline)\b/,
  /^\/\/ swift-tools-version:/,
  /^\/\/\/ <reference /,
  /^-- (\+goose |name: )/,
];

function lineOf(source, offset) {
  return source.slice(0, offset).split('\n').length;
}

function inScript(source, path) {
  const plugins = ['decorators', 'explicitResourceManagement'];
  if (/\.(tsx|jsx|js)$/.test(path)) plugins.push('jsx');
  if (/\.tsx?$/.test(path)) plugins.push('typescript');
  const tree = parse(source, { sourceType: 'unambiguous', plugins, errorRecovery: true });
  return tree.comments.map((comment) => ({
    line: comment.loc.start.line,
    text: source.slice(comment.start, comment.end),
  }));
}

function inCurly(source, path) {
  return scanCurly(source, path).map(({ start, end }) => ({
    line: lineOf(source, start),
    text: source.slice(start, end),
  }));
}

function matching(source, pattern) {
  return [...source.matchAll(pattern)].map(({ 0: text, index }) => ({
    line: lineOf(source, index),
    text,
  }));
}

function inLines(source, mark) {
  return source.split('\n').flatMap((text, index) => {
    const withoutText = text.replace(quoted, (found) => 'x'.repeat(found.length));
    const start = withoutText.search(mark);
    return start === -1 ? [] : [{ line: index + 1, text: text.slice(start).trim() }];
  });
}

function allComments(path, source) {
  if (script.test(path)) return inScript(source, path);
  if (curly.test(path)) return inCurly(source, path);
  if (path.endsWith('.css')) return matching(source, /\/\*[\s\S]*?\*\//g);
  if (markup.test(path)) return matching(source, /<!--[\s\S]*?-->|\/\*[\s\S]*?\*\//g);
  if (path.endsWith('.sql')) return inLines(source, /--|\/\*/);
  if (hashed.test(path) || hashedNames.test(basename(path)) || source.startsWith('#!')) {
    return inLines(source, /(^|\s)#(?!!)|<#/);
  }
  return [];
}

export function commentsIn(path, source) {
  return allComments(path, source).filter(
    ({ text }) => !directives.some((pattern) => pattern.test(text)),
  );
}
