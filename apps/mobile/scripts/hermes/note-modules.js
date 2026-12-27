(function (global) {
  const noted = { modules: new Map(), openedBy: 'the start of the app' };
  let define;

  const defineAndNote = (factory, id, dependencies) => {
    const module = { id, dependencies: Object.values(dependencies ?? {}) };
    noted.modules.set(id, module);
    const load = (...given) => {
      module.openedBy = noted.openedBy;
      factory(...given);
      module.exports = given[4].exports;
    };
    define(load, id, dependencies);
  };

  global.noted = noted;
  Object.defineProperty(global, '__d', {
    configurable: true,
    get: () => define && defineAndNote,
    set: (value) => {
      define = value;
    },
  });
})(globalThis);
