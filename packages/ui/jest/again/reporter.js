const { write } = require('./list');

module.exports = class {
  constructor({ rootDir }) {
    this.rootDir = rootDir;
  }

  onRunComplete(_, { numTotalTestSuites, testResults }) {
    const failed = testResults
      .filter(({ failureMessage }) => failureMessage)
      .map(({ testFilePath }) => testFilePath);
    const isWhole = testResults.length === numTotalTestSuites;
    if (isWhole && failed.length > 0) write(this.rootDir, failed);
  }
};
