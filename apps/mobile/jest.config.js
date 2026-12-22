const base = require('@tsynapse/ui/jest');

module.exports = {
  ...base,
  moduleNameMapper: {
    '^@/(.*)$': '<rootDir>/src/$1',
    '^tsynapse-native$': '<rootDir>/modules/tsynapse-native/src/index',
  },
  setupFilesAfterEnv: [...base.setupFilesAfterEnv, '<rootDir>/src/testing/setup.ts'],
};
