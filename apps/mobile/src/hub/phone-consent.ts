import { t } from '@lingui/core/macro';
import type { Api, Consent, ErrorModel } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { isWorthRetrying } from './failure';
import { endsByItself, toldElsewhere } from './let-pass';
import { beginPhoneWait, isSaidOnPage } from './phone-wait';
import { unwrap } from './unwrap';

export const needsPhone = 'urn:tsynapse:needs-phone';

const consentPath = /\/consents\/([\da-f-]{36})$/;
const lookAgain = 5_000;
const fileContents = 'application/octet-stream';

type Middleware = Parameters<Api['use']>[0];
type Outcome = Consent['state'] | 'cancelled';

async function consentIn(response: Response): Promise<string | undefined> {
  if (response.status !== 403) return undefined;
  try {
    const { type, instance } = (await response.clone().json()) as ErrorModel;
    return type === needsPhone ? consentPath.exec(instance ?? '')?.[1] : undefined;
  } catch {
    return undefined;
  }
}

function cancelled(): Response {
  const problem: ErrorModel = {
    type: 'urn:tsynapse:consents:cancelled',
    status: 403,
    detail: t`You cancelled it before your phone answered.`,
  };
  return new Response(JSON.stringify(problem), {
    status: 403,
    headers: { 'content-type': 'application/problem+json' },
  });
}

export function createPhoneConsents(api: Api, isOver: () => boolean) {
  const kept = new WeakMap<Request, Request>();
  const lookers = new Set<() => void>();
  let turn: Promise<unknown> = Promise.resolve();

  const news = (signal: AbortSignal) =>
    new Promise<void>((resolve) => {
      const look = () => {
        clearTimeout(timer);
        lookers.delete(look);
        signal.removeEventListener('abort', look);
        resolve();
      };
      const timer = setTimeout(look, lookAgain);
      lookers.add(look);
      signal.addEventListener('abort', look);
    });

  const follow = async (consentId: string, stop: AbortController): Promise<Outcome> => {
    const { signal } = stop;
    const params = { path: { consentId } };
    const isStopped = () => signal.aborted || isOver();
    let hide: (() => void) | undefined;
    const endWait = beginPhoneWait();
    const show = ({ says }: Consent) => {
      if (isSaidOnPage()) return;
      hide ??= showToast({
        title: t`Approve this on your phone`,
        message: says,
        tone: 'info',
        stays: true,
        action: { label: t`Cancel`, onPress: () => stop.abort() },
      });
    };
    try {
      while (!isStopped()) {
        const coming = news(signal);
        try {
          const consent = await unwrap(api.GET('/consents/{consentId}', { params, signal }));
          if (consent.state !== 'waiting') return consent.state;
          show(consent);
        } catch (error) {
          if (!isStopped() && !isWorthRetrying(error)) return 'expired';
        }
        await coming;
      }
    } finally {
      hide?.();
      endWait();
    }
    const body = { decision: 'deny' } as const;
    void api.POST('/consents/{consentId}/decision', { params, body }).catch(endsByItself);
    return 'cancelled';
  };

  const inTurn = (work: () => Promise<Outcome>): Promise<Outcome> => {
    const own = turn.then(work);
    turn = own.catch(toldElsewhere);
    return own;
  };

  const afterThePhone = async (
    again: Request,
    response: Response,
    send: (request: Request) => Promise<Response>,
    before?: string,
  ): Promise<Response> => {
    const consentId = await consentIn(response);
    if (consentId === undefined || consentId === before) return response;
    const stop = new AbortController();
    const cancel = () => stop.abort();
    if (again.signal.aborted) cancel();
    again.signal.addEventListener('abort', cancel);
    const outcome = await inTurn(() => follow(consentId, stop));
    again.signal.removeEventListener('abort', cancel);
    if (outcome === 'cancelled') return cancelled();
    if (outcome === 'expired') return response;
    const next = again.clone();
    return afterThePhone(next, await send(again), send, consentId);
  };

  const waitForPhone: Middleware = {
    onRequest: ({ request }) => {
      const { method, headers } = request;
      const isFile = headers.get('content-type')?.startsWith(fileContents) ?? false;
      if (method !== 'GET' && !isFile) kept.set(request, request.clone());
      return undefined;
    },
    onResponse: ({ request, response, options }) => {
      const again = kept.get(request);
      return again ? afterThePhone(again, response, options.fetch) : undefined;
    },
  };

  return {
    waitForPhone,
    look: () => [...lookers].forEach((look) => look()),
  };
}
