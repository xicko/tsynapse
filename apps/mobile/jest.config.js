const base = require('@tsynapse/ui/jest');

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

const browser = {
  preset: 'jest-expo/web',
  displayName: 'browser',
  moduleNameMapper: { ...moduleNameMapper, '\\.css$': '<rootDir>/src/testing/empty.js' },
  testMatch: ['<rootDir>/src/**/*.test.web.ts?(x)'],
  transformIgnorePatterns: base.transformIgnorePatterns,
};

module.exports = { testTimeout: 20_000, projects: [app, browser] };
