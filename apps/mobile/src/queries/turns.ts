export type Turn = {
  readonly work: () => Promise<unknown>;
  readonly before?: () => Promise<unknown>;
  readonly rest?: number;
};

export type Turns = {
  readonly take: (name: string, turn: Turn) => void;
  readonly end: () => void;
};

type Running = { again: boolean; timer?: ReturnType<typeof setTimeout> };

export function createTurns(): Turns {
  const running = new Map<string, Running>();

  async function run(name: string, { work, before, rest = 0 }: Turn) {
    const current: Running = { again: true };
    const isOver = () => running.get(name) !== current;
    running.set(name, current);
    while (current.again && !isOver()) {
      await before?.();
      current.again = false;
      if (isOver()) return;
      await work();
      if (rest > 0 && !isOver()) {
        await new Promise((resolve) => {
          current.timer = setTimeout(resolve, rest);
        });
      }
    }
    if (!isOver()) running.delete(name);
  }

  return {
    take: (name, turn) => {
      const current = running.get(name);
      if (current) current.again = true;
      else void run(name, turn);
    },
    end: () => {
      for (const { timer } of running.values()) clearTimeout(timer);
      running.clear();
    },
  };
}
