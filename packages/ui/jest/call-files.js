exports.getSync = () => {
  const usual = Error.prepareStackTrace;
  Error.prepareStackTrace = (_, calls) => calls;
  const calls = new Error().stack;
  Error.prepareStackTrace = usual;
  return calls.map((call) => ({ fileName: call.getFileName() ?? '' }));
};
