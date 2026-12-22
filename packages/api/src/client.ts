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

async function readProblem(response: Response): Promise<ErrorModel | undefined> {
  if (!response.headers.get('content-type')?.includes('json')) return undefined;
  try {
    return (await response.json()) as ErrorModel;
  } catch {
    return undefined;
  }
}

export type ApiOptions = {
  readonly hubUrl: string;
  readonly fetch?: (request: Request) => Promise<Response>;
};

export function createApi(options: ApiOptions) {
  const client = createFetchClient<paths>({
    baseUrl: apiUrl(options.hubUrl),
    ...(options.fetch ? { fetch: options.fetch } : {}),
  });
  client.use(rejectProblems);
  return client;
}

export type Api = ReturnType<typeof createApi>;

export function apiUrl(hubUrl: string): string {
  return `${hubUrl.replace(/\/+$/, '')}/api/v1`;
}

export function socketUrl(hubUrl: string, path: string): string {
  return `${apiUrl(hubUrl).replace(/^http/, 'ws')}${path}`;
}
