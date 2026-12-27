import { parse } from '@babel/parser';
import { basename } from 'node:path';

import { scanCurly } from './scan-curly.mjs';

const quoted = /"(?:\\.|[^"\\])*"|'[^']*'/g;
const scriptInPage = /(<script\b[^>]*>)([\s\S]*?)(?=<\/script\s*>)/gi;
const code = /```[\s\S]*?```|`[^`\n]*`/g;
const queries = 'one|many|exec|execrows|execresult|execlastid|copyfrom|batch(one|many|exec)';
const directives = [
  /^\/\/go:(build|embed|generate) /,
  /^\/\/go:noinline$/,
  /^\/\/go:linkname \S+( \S+)?$/,
  /^\/\/ indirect$/,
  /^# v\d+\.\d+\.\d+$/,
  /^\/\/ swift-tools-version:\s*[\d.]+$/,
  /^\/\/\/ <reference [^>]*>$/,
  /^-- \+goose (Up|Down|StatementBegin|StatementEnd|NO TRANSACTION)$/,
  new RegExp(`^-- name: \\w+ :(${queries})$`),
];

const kinds = [
  [/\.[cm]?[jt]sx?$/, inScript],
  [/\.(go|kts?|swift|rs|cpp|gradle|jsonc?|json5|jsonl)$|^(go|gotestsum)\.(mod|work)$/, inCurly],
  [/\.css$/, matching(/\/\*[\s\S]*?\*\//g)],
  [/\.(html|svg)$/, inPage],
  [/\.(xml|plist)$/, inMarkup],
  [/\.md$/, (source) => inMarkup(source.replace(code, blank))],
  [/\.sql$/, inLines(/--|\/\*/)],
  [/\.graphql$/, inLines(/#/)],
  [/\.po$/, inLines(/^#(?![:,.~|])/)],
  [/\.(ya?ml|sh|ps1|toml|py|properties|prop|podspec|conf)$/, hashed],
  [
    /^(Dockerfile|Makefile|CODEOWNERS|\.env\.example|\.git(attributes|modules|-blame-ignore-revs))/,
    hashed,
  ],
  [/^\.(git|prettier|gitleaks|docker)ignore$|^\.shellcheckrc$/, hashed],
  [/^(\.npmrc|\.editorconfig|.*\.(ini|nsh))$/, inLines(/(^|\s)[#;]/)],
  [/\.(patch|diff)$/, inPatch],
  [/\.(txt|sum|lock)$|^LICENSE$/, () => []],
];

function lineOf(source, offset) {
  return source.slice(0, offset).split('\n').length;
}

function blank(text) {
  return text.replace(/[^\n]/g, ' ');
}

function inScript(source, path) {
  const plugins = ['decorators', 'explicitResourceManagement'];
  if (/\.(tsx|jsx|js)$/.test(path)) plugins.push('jsx');
  if (/\.[cm]?tsx?$/.test(path)) plugins.push('typescript');
  const tree = parse(source, { sourceType: 'unambiguous', plugins, errorRecovery: true });
  return tree.comments.map((comment) => ({
    line: comment.loc.start.line,
    text: source.slice(comment.start, comment.end),
  }));
}

function inPartOfScript(source, path) {
  try {
    return inScript(source, path);
  } catch {
    return inCurly(source, path);
  }
}

function inCurly(source, path) {
  return scanCurly(source, path).map(({ start, end }) => ({
    line: lineOf(source, start),
    text: source.slice(start, end),
  }));
}

function matching(pattern) {
  return (source) =>
    [...source.matchAll(pattern)].map(({ 0: text, index }) => ({
      line: lineOf(source, index),
      text,
    }));
}

function inMarkup(source) {
  return matching(/<!--[\s\S]*?-->|\/\*[\s\S]*?\*\//g)(source);
}

function inPage(source) {
  const scripts = [...source.matchAll(scriptInPage)].flatMap(({ 1: tag, 2: script, index }) => {
    const before = blank(source.slice(0, index + tag.length));
    return inPartOfScript(before + script, 'page.mjs');
  });
  const page = source.replace(scriptInPage, (_, tag, script) => tag + blank(script));
  return [...inMarkup(page), ...scripts];
}

function inLines(mark) {
  return (source) =>
    source.split('\n').flatMap((text, index) => {
      const withoutText = text.replace(quoted, (found) => 'x'.repeat(found.length));
      const start = withoutText.search(mark);
      return start === -1 ? [] : [{ line: index + 1, text: text.slice(start).trim() }];
    });
}

function hashed(source) {
  return inLines(/(^|\s)#(?!!)|<#/)(source);
}

function inPatch(source) {
  const added = new Map();
  let path = '';
  for (const [index, text] of source.split('\n').entries()) {
    if (text.startsWith('+++ ')) path = text.slice('+++ b/'.length);
    else if (text.startsWith('+')) {
      if (!added.has(path)) added.set(path, []);
      added.get(path)[index] = text.slice(1);
    }
  }
  return [...added].flatMap(([changed, lines]) => {
    const reader = readerOf(changed);
    const read = reader === inScript ? inPartOfScript : reader;
    return read?.(Array.from(lines, (line) => line ?? '').join('\n'), changed) ?? [];
  });
}

function readerOf(path, source = '') {
  const known = kinds.find(([pattern]) => pattern.test(basename(path)));
  if (known) return known[1];
  return source.startsWith('#!') || /(^|\/)\.husky\//.test(path) ? hashed : undefined;
}

export function commentsIn(path, source) {
  return readerOf(path, source)?.(source, path).filter(
    ({ text }) => !directives.some((pattern) => pattern.test(text)),
  );
}
