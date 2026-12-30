import type { AgentProvider, AgentSession } from '@tsynapse/api';

type Model = NonNullable<AgentProvider['models']>[number];

export type OtherModel = { readonly id: string; readonly costs: 'less' | 'more' | 'unknown' };

const partOfName = /[-./@:]/;

function named(models: readonly Model[], wanted: string): Model | undefined {
  const parts = wanted.split(partOfName);
  return models.find(({ id }) => id === wanted) ?? models.find(({ id }) => parts.includes(id));
}

const costOf = ({ cost = 0 }: Model) => cost;

export function otherModel(
  { overload, effort = '' }: AgentSession,
  provider: AgentProvider | undefined,
): OtherModel | undefined {
  const offered = (provider?.models ?? []).filter(({ cost, efforts }) => cost ?? efforts?.length);
  const own = named(offered, overload?.model ?? '');
  if (!own) return undefined;
  const others = offered.filter(
    ({ id, efforts }) => id !== own.id && (effort === '' || !efforts || efforts.includes(effort)),
  );
  if (own.cost === undefined) {
    const at = offered.indexOf(own);
    const next = others.find((model) => offered.indexOf(model) > at) ?? others.at(-1);
    return next && { id: next.id, costs: 'unknown' };
  }
  const known = others
    .filter(({ cost }) => cost !== undefined && cost !== own.cost)
    .toSorted((one, two) => costOf(two) - costOf(one));
  const cheaper = known.find((model) => costOf(model) < costOf(own));
  const dearer = known.findLast((model) => costOf(model) > costOf(own));
  if (cheaper) return { id: cheaper.id, costs: 'less' };
  return dearer && { id: dearer.id, costs: 'more' };
}
