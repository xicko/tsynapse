const { read } = require('./list');

module.exports = (tests) => {
  const failed = read(process.cwd());
  return { filtered: tests.filter((test) => failed.includes(test)) };
};
