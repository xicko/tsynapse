import type { AgentCommand, AgentFile } from '@tsynapse/api';

export type Suggestion = {
  readonly name: string;
  readonly about: string;
  readonly insert: string;
};

const mostCommands = 100;
const parts = /[:._-]/;

function distance(name: string, wanted: string): number {
  if (name.startsWith(wanted)) return 0;
  if (name.split(parts).some((part) => part.startsWith(wanted))) return 1;
  return name.includes(wanted) ? 2 : 3;
}

export function commandsLike(
  commands: readonly AgentCommand[],
  query: string,
): readonly Suggestion[] {
  const wanted = query.toLowerCase();
  const ranked = commands.map((command) => ({
    command,
    rank: distance(command.name.toLowerCase(), wanted),
  }));
  return [0, 1, 2]
    .flatMap((wantedRank) => ranked.filter(({ rank }) => rank === wantedRank))
    .slice(0, mostCommands)
    .map(({ command: { insert, hint, about = '' } }) => ({
      name: hint ? `${insert} ${hint}` : insert,
      about,
      insert,
    }));
}

export function fileSuggestion({ path, insert }: AgentFile): Suggestion {
  const folderEnds = path.lastIndexOf('/');
  return {
    name: path.slice(folderEnds + 1),
    about: folderEnds > 0 ? path.slice(0, folderEnds) : '',
    insert,
  };
}
