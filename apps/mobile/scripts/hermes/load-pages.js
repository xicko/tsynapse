(function (global) {
  const { noted, __r: load, print } = global;
  const all = [...noted.modules.values()];
  const failures = new Map();

  function open(openedBy, action) {
    noted.openedBy = openedBy;
    try {
      action();
    } catch (error) {
      const failure = failures.get(error) ?? { text: String(error?.stack ?? error), openedBy: [] };
      failure.openedBy.push(openedBy);
      failures.set(error, failure);
    }
  }

  function isListOfPages({ exports }) {
    return typeof exports === 'function' && 'keys' in exports && 'resolve' in exports;
  }

  function findPages() {
    for (const { exports, dependencies } of all) {
      if (typeof exports !== 'object' || typeof exports?.App !== 'function') continue;
      for (const id of dependencies) load(id);
    }
    return all.find(isListOfPages)?.exports;
  }

  function loadedLater() {
    return all
      .filter(({ openedBy }) => openedBy)
      .flatMap(({ openedBy, dependencies }) => dependencies.map((id) => ({ id, openedBy })))
      .filter(({ id }) => noted.modules.has(id) && !noted.modules.get(id).openedBy);
  }

  global.ErrorUtils.setGlobalHandler((error) => {
    throw error;
  });
  for (const name of Object.getOwnPropertyNames(global)) open(noted.openedBy, () => global[name]);
  const pages = findPages();
  if (!pages) throw new Error('the list of pages is not where Expo Router had it');
  for (const page of pages.keys()) open(page, () => pages(page));
  for (let later = loadedLater(); later.length > 0; later = loadedLater()) {
    for (const { id, openedBy } of later) open(openedBy, () => load(id));
  }

  print(
    JSON.stringify({
      pages: pages.keys().length,
      modules: all.filter(({ openedBy }) => openedBy).length,
      failures: [...failures.values()],
    }),
  );
})(globalThis);
