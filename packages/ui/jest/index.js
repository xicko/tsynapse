const { transform } = require('jest-expo/jest-preset');

const scripts = '\\.[jt]sx?$';
const modules = '\\.mjs$';
const plugins = [
  require.resolve('@lingui/babel-plugin-lingui-macro'),
  require.resolve('@babel/plugin-transform-dynamic-import'),
];
const compiledPackages = [
  '\\.pnpm',
  '(jest-)?react-native',
  '@react-native',
  'd3-',
  'expo',
  'internmap',
  '@expo',
  '@lingui',
  '@messageformat',
  '@noble',
  '@tanstack/(react-table|table-core|react-store|store)',
  'standard-navigation',
  'franc',
  'trigram-utils',
  'n-gram',
  'collapse-white-space',
];

const compiled = [require.resolve('./transformer'), { ...transform[scripts][1], plugins }];

module.exports = {
  id: 'ui',
  preset: 'jest-expo',
  transform: { [scripts]: compiled, [modules]: compiled },
  maxWorkers: 4,
  workerIdleMemoryLimit: '1GB',
  resolver: require.resolve('./resolver'),
  moduleNameMapper: { '^stacktrace-js$': require.resolve('./call-files') },
  testMatch: ['**/*.test.ts?(x)'],
  setupFilesAfterEnv: ['./in-time', './standing-clock', './in-english', './setup'].map((file) =>
    require.resolve(file),
  ),
  transformIgnorePatterns: [`/node_modules/(?!(${compiledPackages.join('|')}))`],
};
