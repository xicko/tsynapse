const { isKept, read } = require('./list');

exports.againWhatFailed = (config) => {
  if (!isKept()) return config;
  return {
    ...config,
    reporters: ['default', require.resolve('./reporter')],
    ...(read(process.cwd()) && { filter: require.resolve('./filter') }),
  };
};
