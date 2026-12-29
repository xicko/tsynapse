import { plural, t } from '@lingui/core/macro';
import type { AgentMcpServer } from '@tsynapse/api';

import { providerName } from '../names';

import { isUnseen, type ShownServer } from './server-queries';

type Reason = NonNullable<AgentMcpServer['reason']>;
type Words = { readonly short: string; readonly help: string };

const reasons: Readonly<Record<Reason, Words>> = {
  no_program: {
    short: t`Its program is missing`,
    help: t`The program that its settings name is not on this computer. Install it, or correct the path.`,
  },
  not_runnable: {
    short: t`Its program may not run`,
    help: t`The file is there, but this account may not run it. Check its permissions.`,
  },
  no_key: {
    short: t`Its key is missing`,
    help: t`Its settings take a key from a variable that is not set on this computer.`,
  },
  ended: {
    short: t`It stopped at its start`,
    help: t`The program started and stopped again before it answered. Run it in a terminal to see why.`,
  },
  too_slow: {
    short: t`It did not answer in time`,
    help: t`The first start can take longer, for example while it downloads something. Check again.`,
  },
  refused: {
    short: t`It refused the login`,
    help: t`The server did not accept the key or the login in its settings.`,
  },
  wrong_address: {
    short: t`Nothing is at its address`,
    help: t`The server answers, but not at this path. Check the address in its settings.`,
  },
  unreachable: {
    short: t`It cannot be reached`,
    help: t`This computer does not reach its address. Check the address and the network.`,
  },
  other: {
    short: t`It did not start`,
    help: t`The agent gives no reason that is known here. Its own list of servers on this computer says more.`,
  },
};

const origins: Readonly<Record<NonNullable<AgentMcpServer['from']>, string>> = {
  plugin: t`From a plugin.`,
  account: t`From your account at the maker of the agent.`,
  organization: t`From your organization.`,
};

const wordsOf = ({ reason = 'other' }: AgentMcpServer): Words => reasons[reason];

export function stateOf(server: ShownServer): string {
  if (!server.enabled) return t`Off for new sessions`;
  if (isUnseen(server)) return t`On for new sessions`;
  switch (server.state) {
    case 'ready': {
      const count = server.tools.length + server.moreTools;
      return plural(count, { one: '# tool', other: '# tools' });
    }
    case 'off':
      return t`Turned off in its settings`;
    case 'login':
      return t`Waits for a login`;
    case 'failed':
      return wordsOf(server).short;
  }
}

export const isChoice = (server: ShownServer) =>
  !server.fixed && (!server.enabled || server.state !== 'off' || isUnseen(server));

export const canLogInHere = ({ enabled, state, from }: ShownServer) =>
  enabled && state === 'login' && from !== 'account';

export function helpFor(server: ShownServer, provider: string): string | undefined {
  if (!server.enabled || isUnseen(server)) return undefined;
  switch (server.state) {
    case 'ready':
      return undefined;
    case 'off':
      return t`The settings of ${{ providerName: providerName(provider) }} on this computer turn it off, so no session gets it.`;
    case 'login':
      if (loginCommand(server, provider) === undefined) return undefined;
      return canLogInHere(server)
        ? t`Or run this on the computer and log in there.`
        : t`Run this on the computer and log in there. New sessions can use it then.`;
    case 'failed':
      return wordsOf(server).help;
  }
}

export function whereItIs({ host, from }: AgentMcpServer, computer: string): string {
  return [host ? t`Runs at ${host}.` : t`Runs on ${computer}.`, from && origins[from]]
    .filter(Boolean)
    .join(' ');
}

const plainName = /^[\w.@:/ -]+$/;

export function loginCommand(server: AgentMcpServer, provider: string): string | undefined {
  if (
    !server.enabled ||
    server.state !== 'login' ||
    !plainName.test(server.name) ||
    server.name.startsWith('-')
  ) {
    return undefined;
  }
  const name = server.name.includes(' ') ? `"${server.name}"` : server.name;
  return [provider, 'mcp', 'login', name].join(' ');
}
