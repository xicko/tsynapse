import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';

import { patterns } from './patterns.mjs';

const listName = 'private-words.txt';
const between = /[\s_-]+/;
const forPattern = (text) => text.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&');

function patternOf(word) {
  const middle = word.split(between).map(forPattern).join('[\\s_-]{0,3}');
  const end = /[\p{L}\p{N}]$/u.test(word) ? '(?![\\p{L}\\p{N}])' : '';
  return new RegExp(`(?<![\\p{L}\\p{N}])${middle}${end}`, 'iu');
}

export function readList(environment = process.env) {
  const path = join(environment.XDG_CONFIG_HOME || join(homedir(), '.config'), listName);
  try {
    return readFileSync(path, 'utf8')
      .split('\n')
      .map((line, index) => ({ line: index + 1, word: line.trim() }))
      .filter(({ word }) => word !== '' && !word.startsWith('#'))
      .map(({ line, word }) => ({ line, pattern: patternOf(word) }));
  } catch (error) {
    if (error.code === 'ENOENT') return undefined;
    throw error;
  }
}

export const listIsMissing = `There is no ~/.config/${listName} here, so only general patterns were looked for, no names. A contributor needs none.`;

function namesOfProject(folder) {
  const { stdout } = spawnSync('git', ['rev-parse', '--show-toplevel'], {
    cwd: folder,
    encoding: 'utf8',
  });
  try {
    const module = readFileSync(join(stdout.trim(), 'server/go.mod'), 'utf8');
    return /^module [\w.-]+\/([\w.-]+)\/([\w.-]+)/m.exec(module)?.slice(1) ?? [];
  } catch (error) {
    if (error.code === 'ENOENT') return [];
    throw error;
  }
}

export function openFinder({ folder, list = [] }) {
  const names = namesOfProject(folder);
  const own =
    names.length > 0 && new RegExp(`${names.map(forPattern).join('[/.]')}(?![\\w-])`, 'gi');

  return function find(text) {
    const found = patterns
      .filter(({ form, allows }) => [...text.matchAll(form)].some((match) => !allows(match)))
      .map(({ what, instead }) => `${what}. Write ${instead}`);
    const rest = own ? text.replace(own, '') : text;
    for (const { line, pattern } of list) {
      if (pattern.test(rest))
        found.push(`a private word, line ${line} of the list on this computer`);
    }
    return found;
  };
}
