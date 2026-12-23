const { maxWorkers, testTimeout, workerIdleMemoryLimit, ...base } = require('@tsynapse/ui/jest');

const moduleNameMapper = {
  '^@/(.*)$': '<rootDir>/src/$1',
  '^tsynapse-native$': '<rootDir>/modules/tsynapse-native/src/index',
};

const app = {
  ...base,
  displayName: 'app',
  moduleNameMapper,
  setupFilesAfterEnv: [...base.setupFilesAfterEnv, '<rootDir>/src/testing/setup.ts'],
};

const compileForWeb = {
  presets: [require.resolve('expo/internal/babel-preset')],
  caller: { name: 'metro', bundler: 'jest', platform: 'web' },
};

const browser = {
  preset: 'jest-expo/web',
  displayName: 'browser',
  setupFiles: ['<rootDir>/src/testing/browser.js'],
  moduleNameMapper: {
    ...moduleNameMapper,
    '\\.css$': '<rootDir>/src/testing/empty.js',
    '^@react-native/assets-registry/registry$': 'react-native-web/dist/modules/AssetRegistry',
  },
  testMatch: ['<rootDir>/src/**/*.test.web.ts?(x)'],
  transform: { '\\.[jt]sx?$': ['babel-jest', compileForWeb] },
  transformIgnorePatterns: base.transformIgnorePatterns,
};

module.exports = { maxWorkers, testTimeout, workerIdleMemoryLimit, projects: [app, browser] };
