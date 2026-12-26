import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const catalogue = [
  'apps',
  'mobile',
  'node_modules',
  'react-native',
  'gradle',
  'libs.versions.toml',
];
const section = /^# Native Dependencies\n((?:.+\n)+)/m;
const entry = /^([\w-]+)\s*=\s*"(.+)"$/;

const known = {
  boost: ['Boost', 'BSL-1.0', 'https://github.com/boostorg/boost'],
  doubleconversion: [
    'double-conversion',
    'BSD-3-Clause',
    'https://github.com/google/double-conversion',
  ],
  fastFloat: ['fast_float', 'MIT', 'https://github.com/fastfloat/fast_float'],
  fmt: ['fmt', 'MIT', 'https://github.com/fmtlib/fmt'],
  folly: ['Folly', 'Apache-2.0', 'https://github.com/facebook/folly'],
  glog: ['glog', 'BSD-3-Clause', 'https://github.com/google/glog'],
  gflags: ['gflags', 'BSD-3-Clause', 'https://github.com/gflags/gflags'],
  nlohmannjson: ['JSON for Modern C++', 'MIT', 'https://github.com/nlohmann/json'],
};

export function partsNamedIn(versions) {
  const lines = section.exec(versions)?.[1].trim().split('\n') ?? [];
  if (lines.length === 0) throw new Error('React Native does not name its C++ libraries any more');
  return lines.map((line) => {
    const [, key, version] = entry.exec(line) ?? [];
    if (!known[key]) {
      throw new Error(`scripts/licenses/react-native has no license for "${line}" in React Native`);
    }
    const [name, terms, source] = known[key];
    return { key, name, version: version.replaceAll('_', '.'), terms, source };
  });
}

export function worksInReactNative(root) {
  const textOf = (key) =>
    readFileSync(join(root, 'scripts', 'licenses', 'react-native', `${key}.txt`), 'utf8').trim();
  const parts = partsNamedIn(readFileSync(join(root, ...catalogue), 'utf8'));
  return parts.map(({ key, ...part }) => ({ ...part, texts: [textOf(key)] }));
}
