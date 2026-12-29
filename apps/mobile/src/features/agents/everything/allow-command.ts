function quoted(path: string): string {
  return `'${path.replaceAll("'", `'\\''`)}'`;
}

export function allowCommand(program: string, publicKey: string): string {
  return ['sudo', quoted(program), 'owner-key', '--allow', publicKey].join(' ');
}
