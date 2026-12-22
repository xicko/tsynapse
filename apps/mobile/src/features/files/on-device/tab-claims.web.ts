import type { OpenTabClaims } from './types';

const channelName = 'tsynapse-transfers';
const timeToAnswer = 300;

type Message = {
  readonly kind: 'question' | 'held';
  readonly asker: string;
  readonly question: number;
  readonly transferIds: readonly string[];
};

type Question = { readonly transferIds: readonly string[]; readonly held: Set<string> };

export const openTabClaims: OpenTabClaims = (holds) => {
  const tab = `${Math.random()}`;
  const channel = new BroadcastChannel(channelName);
  const open = new Map<number, Question>();
  let asked = 0;

  function claimWhileAsking(asker: string, transferId: string): boolean {
    const questions = [...open.values()].filter(({ transferIds }) =>
      transferIds.includes(transferId),
    );
    if (tab < asker) return questions.length > 0;
    for (const { held } of questions) held.add(transferId);
    return false;
  }

  channel.onmessage = ({ data }: MessageEvent<Message>) => {
    const { kind, asker, question, transferIds } = data;
    if (kind === 'held') {
      if (asker !== tab) return;
      for (const transferId of transferIds) open.get(question)?.held.add(transferId);
      return;
    }
    const mine = transferIds.filter(
      (transferId) => holds(transferId) || claimWhileAsking(asker, transferId),
    );
    if (mine.length === 0) return;
    channel.postMessage({ kind: 'held', asker, question, transferIds: mine } satisfies Message);
  };

  return {
    heldElsewhere: async (transferIds) => {
      asked += 1;
      const question = asked;
      const held = new Set<string>();
      open.set(question, { transferIds, held });
      channel.postMessage({
        kind: 'question',
        asker: tab,
        question,
        transferIds,
      } satisfies Message);
      await new Promise((resolve) => setTimeout(resolve, timeToAnswer));
      open.delete(question);
      return held;
    },
    close: () => channel.close(),
  };
};
