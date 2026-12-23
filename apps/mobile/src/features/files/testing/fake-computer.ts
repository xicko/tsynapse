import type { IntroduceInputBody, Introduction } from '@tsynapse/api';

import { FakeHub, json, problem, type ReceivedRequest } from '@/testing/fake-hub';

import { hashOf, joined } from './content';

type Interrupt = (request: ReceivedRequest) => Promise<Response | undefined> | Response | undefined;

type Expected = {
  readonly wanted: IntroduceInputBody;
  readonly key: string | null;
  content: Uint8Array<ArrayBuffer>;
};

const uploadId = 'direct-1';

export class FakeComputer {
  readonly address = new FakeHub();
  readonly chunks: number[] = [];
  readonly keys: (string | null)[] = [];
  readonly stored: Uint8Array<ArrayBuffer>[] = [];
  expected: Expected | undefined;
  chunkLimit = 10_000;
  beforeIntroduction: Interrupt = () => undefined;
  beforeAppend: Interrupt = () => undefined;
  afterAppend: Interrupt = () => undefined;
  receiverKey = 'receiver-0';
  private introductions = 0;

  constructor(
    hub: FakeHub,
    readonly url = 'http://100.64.0.2:4100',
  ) {
    hub.computers.set(url, this.address);
    hub.respond('post', '/upload-introductions', (request) => this.introduce(request));
    this.address.respond('get', '/uploads/{uploadId}', (request) =>
      this.serve(request, ({ content, wanted }) =>
        json(200, {
          id: uploadId,
          sizeBytes: wanted.sizeBytes,
          receivedBytes: content.length,
          maxChunkBytes: this.chunkLimit,
          expiresAt: new Date(Date.now() + 60_000).toISOString(),
        }),
      ),
    );
    this.address.respond('patch', '/uploads/{uploadId}', async (request) => {
      this.chunks.push(Number(request.headers.get('upload-offset')));
      const interrupted = await this.beforeAppend(request);
      if (interrupted) return this.signed(interrupted);
      const answer = this.serve(request, (expected) => this.append(expected, request));
      return (await this.afterAppend(request)) ?? answer;
    });
    this.address.respond('delete', '/uploads/{uploadId}', (request) =>
      this.serve(request, ({ content, wanted }) => {
        if (content.length === wanted.sizeBytes) return problem(409);
        this.expected = undefined;
        return json(204, undefined);
      }),
    );
  }

  signed(response: Response): Response {
    response.headers.set('Upload-Receiver', this.receiverKey);
    return response;
  }

  private async introduce(request: ReceivedRequest): Promise<Response> {
    const key = request.headers.get('idempotency-key');
    this.keys.push(key);
    const interrupted = await this.beforeIntroduction(request);
    if (interrupted) return interrupted;
    if (this.expected?.key !== key) {
      const wanted = request.body as IntroduceInputBody;
      this.expected = { wanted, key, content: new Uint8Array(0) };
    }
    this.introductions += 1;
    this.receiverKey = `receiver-${this.introductions}`;
    const introduction: Introduction = {
      computerUrl: this.url,
      uploadId,
      senderKey: `sender-${this.introductions}`,
      receiverKey: this.receiverKey,
      expiresAt: new Date(Date.now() + 60_000).toISOString(),
    };
    return json(200, introduction);
  }

  private serve({ headers }: ReceivedRequest, answer: (expected: Expected) => Response): Response {
    const isSender = headers.get('authorization') === `Bearer sender-${this.introductions}`;
    if (!isSender || !this.expected) return problem(404);
    return this.signed(answer(this.expected));
  }

  private append(expected: Expected, { headers, bytes }: ReceivedRequest): Response {
    const at = () => ({ 'Upload-Offset': String(expected.content.length) });
    if (Number(headers.get('upload-offset')) !== expected.content.length) {
      return problem(409, {}, at());
    }
    expected.content = joined([expected.content, bytes]);
    const { sha256, sizeBytes } = expected.wanted;
    if (expected.content.length === sizeBytes) {
      if (hashOf(expected.content) !== sha256) {
        this.expected = undefined;
        return problem(422);
      }
      this.stored.push(expected.content);
    }
    return new Response(null, { status: 204, headers: at() });
  }
}
