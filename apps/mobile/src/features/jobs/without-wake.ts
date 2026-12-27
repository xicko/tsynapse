import { ApiError, type JobParameters } from '@tsynapse/api';

import { fieldErrors } from '@/hub/failure';
import { hubTooOld } from '@/hub/needs-update';
import { hasUnknownProperty } from '@/hub/unknown-property';

export function explainOlderHub(error: unknown): never {
  if ('kind' in fieldErrors(error)) {
    throw new ApiError(422, { type: 'about:blank', detail: hubTooOld });
  }
  throw error;
}

type WithParameters = { readonly parameters?: JobParameters };

export async function orWithoutWake<Body extends WithParameters, Sent>(
  body: Body,
  send: (body: Body) => Promise<Sent>,
): Promise<Sent> {
  try {
    return await send(body);
  } catch (error) {
    const { parameters } = body;
    if (!parameters?.agent?.wake || !hasUnknownProperty(error)) throw error;
    const { wake: _, ...agent } = parameters.agent;
    return send({ ...body, parameters: { ...parameters, agent } });
  }
}
