export type KeyPurpose = 'everything' | 'steps';

function quoted(path: string): string {
  return `'${path.replaceAll("'", `'\\''`)}'`;
}

const forPurpose = (purpose: KeyPurpose) => (purpose === 'steps' ? ['--for', 'steps'] : []);

export function allowCommand(program: string, publicKey: string, purpose: KeyPurpose): string {
  return ['sudo', quoted(program), 'owner-key', '--allow', publicKey, ...forPurpose(purpose)].join(
    ' ',
  );
}

export function forgetCommand(program: string, purpose: KeyPurpose): string {
  return ['sudo', quoted(program), 'owner-key', '--forget', ...forPurpose(purpose)].join(' ');
}
