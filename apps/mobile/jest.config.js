const { maxWorkers, testTimeout, workerIdleMemoryLimit, ...base } = require('@tsynapse/ui/jest');
const { inTurn } = require('@tsynapse/ui/jest/in-turn');

const moduleNameMapper = {
  '^@/(.*)$': '<rootDir>/src/$1',
  '^tsynapse-native$': '<rootDir>/modules/tsynapse-native/src/index',
  '\\.wasm$': '<rootDir>/src/testing/empty.js',
};

const app = {
  ...base,
  id: 'app',
  displayName: 'app',
  moduleNameMapper,
  setupFilesAfterEnv: [...base.setupFilesAfterEnv, '<rootDir>/src/testing/setup.ts'],
};

const scripts = '\\.[jt]sx?$';
const compileForWeb = {
  presets: [require.resolve('expo/internal/babel-preset')],
  caller: { name: 'metro', bundler: 'jest', platform: 'web' },
};

const browser = {
  id: 'browser',
  preset: 'jest-expo/web',
  displayName: 'browser',
  setupFiles: ['<rootDir>/src/testing/browser.js'],
  moduleNameMapper: {
    ...moduleNameMapper,
    '\\.css$': '<rootDir>/src/testing/empty.js',
    '^@react-native/assets-registry/registry$': 'react-native-web/dist/modules/AssetRegistry',
  },
  testMatch: ['<rootDir>/src/**/*.test.web.ts?(x)'],
  transform: { [scripts]: [base.transform[scripts][0], compileForWeb] },
  transformIgnorePatterns: base.transformIgnorePatterns,
};

module.exports = inTurn({
  maxWorkers,
  testTimeout,
  workerIdleMemoryLimit,
  projects: [app, browser],
});
