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
  resolver: require.resolve('./resolver'),
  setupFilesAfterEnv: [require.resolve('./setup')],
  transformIgnorePatterns: [`/node_modules/(?!(${compiledPackages.join('|')}))`],
};
