import { readdirSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

import { parse } from 'acorn';
import { fullAncestor, simple } from 'acorn-walk';

import {
  exceptions,
  globals,
  iteratorMethods,
  iteratorSources,
  members,
  statics,
  styleKeys,
  styles,
  styleTokens,
} from './webkit-gaps.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const oldest = '15.6';
const newestLanguage = 2022;
const globalObjects = new Set(['globalThis', 'self', 'window']);

function nameOf(node) {
  if (node.type === 'ChainExpression') return nameOf(node.expression);
  if (node.type === 'Identifier') return node.name;
  if (node.type !== 'MemberExpression' || node.computed) return undefined;
  const owner = nameOf(node.object);
  if (owner === undefined || globalObjects.has(owner)) return node.property.name;
  return `${owner}.${node.property.name}`;
}

function iteratorOf(node) {
  if (node.type !== 'CallExpression' || node.arguments.length > 0) return undefined;
  const source = node.callee.property?.name;
  return iteratorSources.has(source) ? source : undefined;
}

function gapOf(node) {
  const name = nameOf(node);
  if (node.type === 'Identifier') return globals.has(name) ? [name, globals.get(name)] : undefined;
  if (node.type !== 'MemberExpression' || node.computed) return undefined;
  for (const known of [globals, statics]) if (known.has(name)) return [name, known.get(name)];
  const member = node.property.name;
  if (members.has(member)) return [member, members.get(member)];
  const source = iteratorOf(node.object);
  return source && iteratorMethods.has(member)
    ? [`${source}().${member}`, iteratorMethods.get(member)]
    : undefined;
}

const isBranch = ({ type }) => type === 'IfStatement' || type === 'ConditionalExpression';

function isTested(node, ancestors) {
  let child = node;
  for (const parent of ancestors.slice(0, -1).reverse()) {
    if (parent.type === 'CallExpression') return parent.callee === child && parent.optional;
    if (parent.type === 'MemberExpression' && parent.optional) return true;
    if (parent.type === 'UnaryExpression') return ['!', 'typeof', 'void'].includes(parent.operator);
    if (parent.type === 'BinaryExpression') return /^[!=]==?$/.test(parent.operator);
    if (parent.type === 'LogicalExpression' && parent.left === child) return true;
    if (isBranch(parent)) return parent.test === child;
    if (!['ChainExpression', 'LogicalExpression', 'MemberExpression'].includes(parent.type)) {
      return false;
    }
    child = parent;
  }
  return false;
}

function findGaps(module, text) {
  const used = [];
  const tested = new Set();
  const tokens = [];
  const lookAt = (value) => {
    if (typeof value !== 'string') return;
    for (const [name, since, pattern] of styleTokens) {
      if (pattern.test(value)) tokens.push({ name: `${name}, ${value}`, since });
    }
    if (/\(\?<[=!]/.test(value)) tokens.push({ name: 'a lookbehind', since: '16.4' });
  };
  fullAncestor(module, (node, _, ancestors) => {
    if (node.type === 'StaticBlock') used.push({ name: 'a static block', since: '16.4', node });
    if (node.type === 'Literal') lookAt(node.regex?.pattern ?? node.value);
    if (node.type === 'Property' && !node.computed) {
      lookAt(node.key.value);
      const style = styleKeys.get(node.key.name ?? node.key.value);
      if (style) used.push({ name: style.property, since: style.since, node });
    }
    if (node.type === 'CallExpression' && nameOf(node.callee) === 'CSS.supports') {
      tested.add(node.arguments[0]?.value);
    }
    if (node.type === 'BinaryExpression' && node.operator === 'in') tested.add(node.left.value);
    const [name, since] = gapOf(node) ?? [];
    if (name === undefined) return;
    if (isTested(node, ancestors)) tested.add(name);
    else used.push({ name, since, node });
  });
  const code = text.slice(module.start, module.end);
  const isException = ({ name }) =>
    exceptions.some((known) => known.name === name && known.module.test(code));
  const last = (name) => name.split('.').at(-1);
  return [
    ...tokens,
    ...used
      .filter(({ name }) => !tested.has(name) && !tested.has(last(name)))
      .filter((use) => !isException(use))
      .map(({ name, since, node }) => ({
        name,
        since,
        near: text.slice(Math.max(module.start, node.start - 60), node.end + 60),
      })),
  ];
}

function parseScript(path) {
  const text = readFileSync(join(root, path), 'utf8');
  try {
    return { text, program: parse(text, { ecmaVersion: newestLanguage, sourceType: 'script' }) };
  } catch (error) {
    return { text, error };
  }
}

function membersAddedBy(program) {
  const added = [];
  simple(program, {
    CallExpression({ callee, arguments: [owner, name] }) {
      if (nameOf(callee) !== 'Object.defineProperty') return;
      if (owner && nameOf(owner)?.endsWith('.prototype') && name?.type === 'Literal') {
        added.push(name.value);
      }
    },
  });
  return added;
}

function checkScript({ text, program, error }, added) {
  if (error) {
    return [{ name: `syntax after ES${newestLanguage}`, since: 'unknown', near: error.message }];
  }
  return program.body
    .flatMap((module) => findGaps(module, text))
    .filter(({ name }) => !added.has(name));
}

function checkStyles(text) {
  return styles
    .filter(([, , pattern, prefixed]) => pattern.test(text) && !prefixed?.test(text))
    .map(([name, since]) => ({ name, since }));
}

const checked = /\.(?:css|html|js)$/;

function check(path) {
  if (scripts.has(path)) return checkScript(scripts.get(path), addedMembers);
  const text = readFileSync(join(root, path), 'utf8');
  if (path.endsWith('.css')) return checkStyles(text);
  return checkStyles(
    [...text.matchAll(/<style[^>]*>(.*?)<\/style>/gs)].map(([, css]) => css).join(),
  );
}

let failed = false;
const paths = readdirSync(root, { recursive: true }).filter((path) => checked.test(path));
const scripts = new Map(
  paths.filter((path) => path.endsWith('.js')).map((path) => [path, parseScript(path)]),
);
const addedMembers = new Set(
  [...scripts.values()].flatMap(({ program }) => (program ? membersAddedBy(program) : [])),
);

for (const path of paths) {
  for (const { name, since, near } of check(path)) {
    failed = true;
    const known = since === 'none' ? 'no Safari has it' : `Safari has it since ${since}`;
    console.error(`${path} needs ${name}, but Safari ${oldest} must run it: ${known}`);
    if (near) console.error(`  ${near.replaceAll(/\s+/g, ' ')}`);
  }
}
process.exit(failed ? 1 : 0);
