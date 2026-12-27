(function (global) {
  const plain = {
    then: undefined,
    toJSON: undefined,
    length: 0,
    toString: () => '',
    valueOf: () => 0,
  };

  const madeUp = (known = {}) =>
    new Proxy(function () {}, {
      apply: () => madeUp(),
      construct: () => madeUp(),
      get(target, name) {
        if (name === 'prototype') return target.prototype;
        if (name === Symbol.iterator) return () => [][Symbol.iterator]();
        if (name === Symbol.toPrimitive) return () => 0;
        if (Object.hasOwn(known, name)) return known[name];
        if (typeof name === 'symbol' || Object.hasOwn(plain, name)) return plain[name];
        known[name] = madeUp();
        return known[name];
      },
      set(target, name, value) {
        known[name] = value;
        return true;
      },
    });

  class EventEmitter {
    addListener() {
      return { remove() {} };
    }
    removeListener() {}
    removeAllListeners() {}
    emit() {}
    listenerCount() {
      return 0;
    }
  }
  class SharedObject extends EventEmitter {
    release() {}
  }

  let timers = 0;
  const laterNever = () => ++timers;

  global.RN$Bridgeless = true;
  global.RN$registerCallableModule = () => {};
  global.RN$registerExceptionListener = () => {};
  global.RN$handleException = (error, isFatal) => {
    if (isFatal) throw error;
    return true;
  };
  global.__nativeComponentRegistry__hasComponent = () => true;
  global.nativeModuleProxy = madeUp({
    PlatformConstants: madeUp({
      getConstants: () => ({
        Version: 36,
        reactNativeVersion: { major: 0, minor: 88, patch: 2, prerelease: null },
      }),
    }),
    SourceCode: madeUp({ getConstants: () => ({ scriptURL: 'assets://index.android.bundle' }) }),
  });
  global.nativeFabricUIManager = madeUp();
  global.__workletsModuleProxy = madeUp();
  global.__reanimatedModuleProxy = madeUp();
  global.expo = {
    EventEmitter,
    NativeModule: class NativeModule extends EventEmitter {},
    SharedObject,
    SharedRef: class SharedRef extends SharedObject {},
    modules: madeUp({
      ExponentConstants: madeUp({ manifest: { name: 'tsynapse', slug: 'tsynapse' } }),
      ExpoLocalization: madeUp({
        getLocales: () => [{ languageTag: 'en-US', languageCode: 'en' }],
      }),
    }),
    getViewConfig: () => ({ validAttributes: {}, directEventTypes: {} }),
    uuidv4: () => '00000000-0000-4000-8000-000000000000',
    uuidv5: () => '00000000-0000-5000-8000-000000000000',
  };
  global.nativeLoggingHook = () => {};
  global.nativePerformanceNow = () => Date.now();
  global.setTimeout = global.setInterval = global.setImmediate = laterNever;
  global.requestAnimationFrame = global.requestIdleCallback = laterNever;
  global.clearTimeout = global.clearInterval = global.clearImmediate = () => {};
  global.cancelAnimationFrame = global.cancelIdleCallback = () => {};
})(globalThis);
