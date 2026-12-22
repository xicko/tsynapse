import type { FakeHub } from './fake-hub';
import { createGate } from './gate';

export function holdThenFail(hub: FakeHub, method: string, path: string, detail: string) {
  const answer = createGate();
  hub.respond(method, path, async () => {
    await answer.pass();
    return Response.json(
      { status: 500, title: 'Failed', detail },
      { status: 500, headers: { 'content-type': 'application/problem+json' } },
    );
  });
  return answer;
}
