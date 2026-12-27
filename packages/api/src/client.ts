import createFetchClient, { type Middleware } from 'openapi-fetch';

import type { ErrorModel, paths } from './schema.ts';

export class ApiError extends Error {
  readonly status: number;
  readonly problem: ErrorModel | undefined;
  readonly headers: Headers;

  constructor(status: number, problem: ErrorModel | undefined, headers = new Headers()) {
    super(problem?.detail ?? problem?.title ?? `The hub answered ${status}`);
    this.name = 'ApiError';
    this.status = status;
    this.headers = headers;
    this.problem = problem;
  }
}

const rejectProblems: Middleware = {
  async onResponse({ response }) {
    if (response.ok) return undefined;
    throw new ApiError(response.status, await readProblem(response), response.headers);
  },
};

const askInLanguage = (language: () => string): Middleware => ({
  onRequest({ request }) {
    request.headers.set('Accept-Language', language());
    return request;
  },
});

async function readProblem(response: Response): Promise<ErrorModel | undefined> {
  if (!response.headers.get('content-type')?.includes('json')) return undefined;
  try {
    return (await response.json()) as ErrorModel;
  } catch {
    return undefined;
  }
}

export type ApiOptions = {
  readonly hubUrl: string | (() => string);
  readonly fetch?: (request: Request) => Promise<Response>;
  readonly language?: () => string;
};

export function createApi({ hubUrl, fetch, language = () => 'en' }: ApiOptions) {
  const addressNow = typeof hubUrl === 'function' ? hubUrl : () => hubUrl;
  class RequestToHub extends Request {
    constructor(path: string, init?: RequestInit) {
      super(`${apiUrl(addressNow())}${path}`, init);
    }
  }
  const client = createFetchClient<paths>({
    Request: RequestToHub as typeof Request,
    ...(fetch ? { fetch } : {}),
  });
  client.use(rejectProblems, askInLanguage(language));
  return client;
}

export type Api = ReturnType<typeof createApi>;

export function apiUrl(hubUrl: string): string {
  return `${hubUrl.replace(/\/+$/, '')}/api/v1`;
}

export function socketUrl(hubUrl: string, path: string): string {
  return `${apiUrl(hubUrl).replace(/^http/, 'ws')}${path}`;
}
