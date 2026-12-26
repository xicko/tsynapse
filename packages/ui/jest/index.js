const { transform } = require('jest-expo/jest-preset');

const scripts = '\\.[jt]sx?$';
const compiledPackages = [
  '\\.pnpm',
  '(jest-)?react-native',
  '@react-native',
  'expo',
  '@expo',
  '@noble',
  '@tanstack/(react-table|table-core|react-store|store)',
  'moti',
  'standard-navigation',
];

module.exports = {
  id: 'ui',
  preset: 'jest-expo',
  transform: { [scripts]: [require.resolve('./transformer'), transform[scripts][1]] },
  maxWorkers: 4,
  workerIdleMemoryLimit: '1GB',
  testTimeout: 60_000,
  resolver: require.resolve('./resolver'),
  testMatch: ['**/*.test.ts?(x)'],
  setupFilesAfterEnv: [require.resolve('./setup')],
  transformIgnorePatterns: [`/node_modules/(?!(${compiledPackages.join('|')}))`],
};
