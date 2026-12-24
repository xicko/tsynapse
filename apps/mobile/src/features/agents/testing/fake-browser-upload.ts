type Listener = ((event: { loaded: number; total: number }) => void) | null;

export type BrowserUpload = {
  readonly url: string;
  readonly content: Blob;
  readonly progress: (loaded: number, total: number) => void;
  readonly answer: (status: number, body: object) => void;
  readonly lose: () => void;
  isAborted: boolean;
};

export const uploads: BrowserUpload[] = [];

class FakeXMLHttpRequest {
  upload: { onprogress: Listener } = { onprogress: null };
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  onabort: (() => void) | null = null;
  onloadend: (() => void) | null = null;
  status = 0;
  responseText = '';
  private url = '';
  private sent: BrowserUpload | undefined;

  open(_method: string, url: string) {
    this.url = url;
  }

  setRequestHeader() {}

  getResponseHeader() {
    return this.status < 400 ? 'application/json' : 'application/problem+json';
  }

  send(content: Blob) {
    this.sent = {
      url: this.url,
      content,
      isAborted: false,
      progress: (loaded, total) => this.upload.onprogress?.({ loaded, total }),
      answer: (status, body) => {
        this.status = status;
        this.responseText = JSON.stringify(body);
        this.onload?.();
        this.onloadend?.();
      },
      lose: () => {
        this.onerror?.();
        this.onloadend?.();
      },
    };
    uploads.push(this.sent);
  }

  abort() {
    if (this.sent) this.sent.isAborted = true;
    this.onabort?.();
    this.onloadend?.();
  }
}

export function installBrowserUploads() {
  const original = globalThis.XMLHttpRequest;
  beforeEach(() => {
    uploads.length = 0;
    globalThis.XMLHttpRequest = FakeXMLHttpRequest as unknown as typeof XMLHttpRequest;
  });
  afterEach(() => {
    globalThis.XMLHttpRequest = original;
  });
}
