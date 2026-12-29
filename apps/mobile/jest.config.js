const { maxWorkers, workerIdleMemoryLimit, ...base } = require('@tsynapse/ui/jest');
const { againWhatFailed } = require('@tsynapse/ui/jest/again');
const { inTurn } = require('@tsynapse/ui/jest/in-turn');

const moduleNameMapper = {
  ...base.moduleNameMapper,
  '^@/(.*)$': '<rootDir>/src/$1',
  '^tsynapse-native$': '<rootDir>/modules/tsynapse-native/src/index',
  '\\.wasm$': '<rootDir>/src/testing/empty.js',
};

const app = {
  ...base,
  id: 'app',
  displayName: 'app',
  moduleNameMapper,
  transform: { ...base.transform, '\\.po$': '<rootDir>/src/testing/catalog.mjs' },
  setupFilesAfterEnv: [
    ...base.setupFilesAfterEnv,
    '<rootDir>/src/testing/setup.ts',
    '<rootDir>/src/testing/nothing-early.js',
  ],
};

const scripts = '\\.[jt]sx?$';
const modules = '\\.mjs$';
const { plugins } = base.transform[scripts][1];
const compileForWeb = {
  ...base.transform[scripts][1],
  presets: [require.resolve('babel-preset-expo')],
  caller: { name: 'metro', bundler: 'jest', platform: 'web' },
  plugins,
};

const compiled = [base.transform[scripts][0], compileForWeb];
const asset = require.resolve('jest-expo/src/preset/assetFileTransformer.js');

const browser = {
  id: 'browser',
  preset: 'jest-expo/web',
  displayName: 'browser',
  setupFiles: ['<rootDir>/src/testing/browser.js'],
  setupFilesAfterEnv: [
    require.resolve('@tsynapse/ui/jest/in-time'),
    require.resolve('@tsynapse/ui/jest/standing-clock'),
    require.resolve('@tsynapse/ui/jest/in-english'),
  ],
  moduleNameMapper: {
    ...moduleNameMapper,
    '\\.css$': '<rootDir>/src/testing/empty.js',
    '^@react-native/assets-registry/registry$': 'react-native-web/dist/modules/AssetRegistry',
  },
  testMatch: ['<rootDir>/src/**/*.test.web.ts?(x)'],
  transform: { [scripts]: compiled, [modules]: compiled, '\\.woff2$': asset },
  transformIgnorePatterns: base.transformIgnorePatterns,
};

module.exports = inTurn(
  againWhatFailed({
    maxWorkers,
    workerIdleMemoryLimit,
    projects: [app, browser],
  }),
);
