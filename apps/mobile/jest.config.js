const base = require('@tsynapse/ui/jest');

module.exports = {
  ...base,
  testTimeout: 20_000,
  moduleNameMapper: { '^@/(.*)$': '<rootDir>/src/$1' },
  setupFilesAfterEnv: [...base.setupFilesAfterEnv, '<rootDir>/src/testing/setup.ts'],
};
