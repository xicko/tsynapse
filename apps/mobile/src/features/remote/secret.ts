export type Secret = {
  readonly take: () => string;
};

export function createSecret(value: string): Secret {
  let held: string | undefined = value;
  return {
    take: () => {
      if (held === undefined) throw new Error('This secret was already used.');
      const taken = held;
      held = undefined;
      return taken;
    },
  };
}
