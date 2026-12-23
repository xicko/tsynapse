const compiledPackages = [
  '\\.pnpm',
  '(jest-)?react-native',
  '@react-native',
  'expo',
  '@expo',
  '@noble',
  'moti',
  'standard-navigation',
];

module.exports = {
  preset: 'jest-expo',
  maxWorkers: 4,
  workerIdleMemoryLimit: '1GB',
  testTimeout: 60_000,
  resolver: require.resolve('./resolver'),
  testMatch: ['**/*.test.ts?(x)'],
  setupFilesAfterEnv: [require.resolve('./setup')],
  transformIgnorePatterns: [`/node_modules/(?!(${compiledPackages.join('|')}))`],
};
