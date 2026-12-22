export function createGate() {
  const { promise, resolve } = Promise.withResolvers<undefined>();
  let reached = false;
  return {
    pass: () => {
      reached = true;
      return promise;
    },
    open: () => resolve(undefined),
    wasReached: () => reached,
  };
}
