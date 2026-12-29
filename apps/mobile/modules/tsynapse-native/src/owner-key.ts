export type OwnerKeyState = {
  readonly state: 'unsupported' | 'no-fingerprint' | 'missing' | 'invalid' | 'there';
  readonly publicKey: string | null;
  readonly code: string | null;
};

export type OwnerStatement = {
  readonly action: string;
  readonly subject: string;
  readonly about: string;
  readonly computer: string;
  readonly computerName: string;
  readonly number: string;
  readonly until: number;
};

export type SignedStatement = {
  readonly outcome: 'signed' | 'cancelled' | 'blocked' | 'invalid';
  readonly signature: string | null;
};

export type OwnerKey = {
  readonly read: () => Promise<OwnerKeyState>;
  readonly create: () => Promise<OwnerKeyState>;
  readonly sign: (
    statement: OwnerStatement,
    words: { readonly title: string; readonly description: string; readonly cancel: string },
  ) => Promise<SignedStatement>;
};
