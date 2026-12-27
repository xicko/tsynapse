import type { Me } from '@tsynapse/api';

import { askHub } from './ask-hub';
import { rememberPlace } from './hub-places';
import { addressesIn, othersFor, savedRoute, saveRoute } from './saved-route';
import { onLate, tellMoved } from './traffic';

const headStart = 1_000;

export type HubRoute = {
  readonly address: () => string;
  readonly subscribe: (listener: () => void) => () => void;
  readonly learn: (told: Pick<Me, 'hubId' | 'hubAddresses'>) => void;
  readonly doubt: () => void;
  readonly watch: () => () => void;
};

const late = () =>
  new Promise<false>((resolve) => {
    setTimeout(() => resolve(false), headStart);
  });

function firstFound(searches: readonly Promise<string | undefined>[]): Promise<string | undefined> {
  return new Promise((resolve) => {
    for (const search of searches) {
      void search.then((address) => {
        if (address !== undefined) resolve(address);
      });
    }
    void Promise.all(searches).then(() => resolve(undefined));
  });
}

export function createHubRoute(hubUrl: string): HubRoute {
  const listeners = new Set<() => void>();
  let route = savedRoute(hubUrl);
  let searching: { readonly controller: AbortController; readonly over: Promise<void> } | undefined;

  const address = () => route?.present ?? hubUrl;

  function moveTo(present: string) {
    if (!route) return;
    const from = route.present;
    route = { ...route, present };
    saveRoute(hubUrl, route);
    tellMoved(from, present);
    for (const listener of [...listeners]) listener();
  }

  async function findOther(signal: AbortSignal): Promise<string | undefined> {
    if (!route) return undefined;
    const { hubId, others, present } = route;
    const here = askHub(present, signal).then((answer) => answer !== undefined);
    const elsewhere = [hubUrl, ...others].filter((other) => other !== present);
    const found = await firstFound(
      elsewhere.map(async (other) => {
        const answer = await askHub(other, signal);
        return answer?.hubId === hubId ? other : undefined;
      }),
    );
    if (found === undefined) return undefined;
    return (await Promise.race([here, late()])) ? undefined : found;
  }

  async function searchUntil(controller: AbortController) {
    const found = await findOther(controller.signal);
    if (searching?.controller !== controller) return;
    controller.abort();
    searching = undefined;
    if (found !== undefined) moveTo(found);
  }

  function search(): Promise<void> {
    if (!route || route.others.length === 0) return Promise.resolve();
    if (!searching) {
      const controller = new AbortController();
      searching = { controller, over: searchUntil(controller) };
    }
    return searching.over;
  }

  return {
    address,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    learn: ({ hubId, hubAddresses }) => {
      const named = addressesIn(hubAddresses);
      const others = othersFor(hubUrl, named);
      const present = address();
      const isStillNamed = present === hubUrl || others.includes(present);
      route = { hubId, others: isStillNamed ? others : [...others, present], present, named };
      saveRoute(hubUrl, route);
      rememberPlace(hubUrl, hubId);
    },
    doubt: () => void search(),
    watch: () => {
      const stopListening = onLate(address, search);
      return () => {
        stopListening();
        searching?.controller.abort();
        searching = undefined;
      };
    },
  };
}
