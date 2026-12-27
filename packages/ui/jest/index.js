const { transform } = require('jest-expo/jest-preset');

const scripts = '\\.[jt]sx?$';
const modules = '\\.mjs$';
const loadsOnDemand = {
  plugins: [require.resolve('@babel/plugin-transform-dynamic-import')],
};
const compiledPackages = [
  '\\.pnpm',
  '(jest-)?react-native',
  '@react-native',
  'd3-',
  'expo',
  'internmap',
  '@expo',
  '@noble',
  '@tanstack/(react-table|table-core|react-store|store)',
  'standard-navigation',
];

const loadsLateParts = [require.resolve('@babel/plugin-transform-dynamic-import')];
const compiled = [
  require.resolve('./transformer'),
  { ...transform[scripts][1], plugins: loadsLateParts },
];

module.exports = {
  id: 'ui',
  preset: 'jest-expo',
  transform: { [scripts]: compiled, [modules]: compiled },
  maxWorkers: 4,
  workerIdleMemoryLimit: '1GB',
  testTimeout: 60_000,
  resolver: require.resolve('./resolver'),
  testMatch: ['**/*.test.ts?(x)'],
  setupFilesAfterEnv: [require.resolve('./standing-clock'), require.resolve('./setup')],
  transformIgnorePatterns: [`/node_modules/(?!(${compiledPackages.join('|')}))`],
};
