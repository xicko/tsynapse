import type { LiveBlock, LiveEnding, LiveFrame, LiveKind } from './live-frames';

export type ShownBlock = {
  readonly id: string;
  readonly kind: LiveKind;
  readonly floor: number;
  readonly end: { readonly sequence: number | undefined } | undefined;
};

export type LiveState = {
  readonly blocks: readonly ShownBlock[];
  readonly isConnected: boolean;
};

export type LiveBlocks = {
  readonly show: (frame: LiveFrame) => void;
  readonly lose: () => void;
  readonly sawEvents: (newest: number) => void;
  readonly forget: (ids: Iterable<string>) => void;
  readonly rest: () => void;
  readonly isNew: (id: string) => boolean;
  readonly enter: (id: string) => void;
  readonly getState: () => LiveState;
  readonly textOf: (id: string) => string;
  readonly subscribe: (listener: () => void) => () => void;
};

export const leavingTime = 400;

const longest: Readonly<Record<LiveKind, number>> = {
  message: 400_000,
  thinking: 32_000,
  output: 8_000,
  checking: 1_000,
};

function lastPart(kind: LiveKind, text: string): string {
  return text.length > longest[kind] ? text.slice(-longest[kind]) : text;
}

export function isLeaving({ end }: ShownBlock): boolean {
  return end !== undefined && end.sequence === undefined;
}

export function createLiveBlocks(): LiveBlocks {
  const listeners = new Set<() => void>();
  const texts = new Map<string, string>();
  const entering = new Set<string>();
  let state: LiveState = { blocks: [], isConnected: false };
  let newest = 0;

  function tell() {
    for (const listener of listeners) listener();
  }

  function change(next: Partial<LiveState>) {
    state = { ...state, ...next };
  }

  function find(id: string): ShownBlock | undefined {
    return state.blocks.find((known) => known.id === id);
  }

  function remove(ids: ReadonlySet<string>) {
    if (!state.blocks.some(({ id }) => ids.has(id))) return;
    for (const id of ids) {
      if (find(id)?.kind === 'message') texts.delete(id);
      entering.delete(id);
    }
    change({ blocks: state.blocks.filter(({ id }) => !ids.has(id)) });
  }

  function add({ id, kind, text }: LiveBlock) {
    for (const old of texts.keys()) {
      if (!find(old)) texts.delete(old);
    }
    texts.set(id, lastPart(kind, text));
    change({ blocks: [...state.blocks, { id, kind, floor: newest, end: undefined }] });
  }

  function leave(ids: readonly string[]) {
    if (ids.length === 0) return;
    const end = { sequence: undefined };
    change({
      blocks: state.blocks.map((block) => (ids.includes(block.id) ? { ...block, end } : block)),
    });
    setTimeout(() => {
      remove(new Set(ids.filter((id) => isLeavingStill(id))));
      tell();
    }, leavingTime);
  }

  function isLeavingStill(id: string): boolean {
    const block = find(id);
    return block !== undefined && isLeaving(block);
  }

  function finish({ id, sequence }: LiveEnding) {
    const block = find(id);
    if (!block || block.end) return;
    if (sequence !== undefined) newest = Math.max(newest, sequence);
    if (block.kind !== 'message') remove(new Set([id]));
    else if (sequence === undefined) leave([id]);
    else {
      const end = { sequence };
      change({
        blocks: state.blocks.map((other) => (other === block ? { ...other, end } : other)),
      });
    }
  }

  function replace(blocks: readonly LiveBlock[], ended: readonly LiveEnding[]) {
    const isOpen = new Set(blocks.map(({ id }) => id));
    for (const { id, end } of state.blocks) {
      if (end || isOpen.has(id)) continue;
      finish(ended.find((ending) => ending.id === id) ?? { id, sequence: undefined });
    }
    for (const { sequence = 0 } of ended) newest = Math.max(newest, sequence);
    for (const block of blocks) {
      if (find(block.id)) texts.set(block.id, lastPart(block.kind, block.text));
      else add(block);
    }
    change({ isConnected: true });
  }

  function apply(frame: LiveFrame) {
    switch (frame.type) {
      case 'snapshot':
        replace(frame.blocks, frame.ended);
        break;
      case 'open':
        if (find(frame.block.id)) return;
        add(frame.block);
        entering.add(frame.block.id);
        break;
      case 'text': {
        const block = find(frame.id);
        if (!block || block.end) return;
        texts.set(block.id, lastPart(block.kind, (texts.get(block.id) ?? '') + frame.text));
        break;
      }
      case 'done':
        finish(frame.ending);
        break;
    }
  }

  return {
    show: (frame) => {
      apply(frame);
      tell();
    },
    lose: () => {
      if (!state.isConnected) return;
      change({ isConnected: false });
      tell();
    },
    sawEvents: (sequence) => {
      newest = Math.max(newest, sequence);
      const passed = state.blocks.filter(({ end }) => end?.sequence && end.sequence <= sequence);
      if (passed.length === 0) return;
      leave(passed.map(({ id }) => id));
      tell();
    },
    forget: (ids) => {
      const before = state;
      remove(new Set(ids));
      if (state !== before) tell();
    },
    rest: () => {
      const left = state.blocks.filter((block) => !isLeaving(block));
      if (left.length === 0) return;
      remove(new Set(left.filter(({ kind }) => kind !== 'message').map(({ id }) => id)));
      leave(left.filter(({ kind }) => kind === 'message').map(({ id }) => id));
      tell();
    },
    isNew: (id) => entering.has(id),
    enter: (id) => void entering.delete(id),
    getState: () => state,
    textOf: (id) => texts.get(id) ?? '',
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
