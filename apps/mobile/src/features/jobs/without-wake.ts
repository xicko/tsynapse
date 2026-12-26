import type { JobParameters } from '@tsynapse/api';

import { hasUnknownProperty } from '@/hub/unknown-property';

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
