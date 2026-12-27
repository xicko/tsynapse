export type Risk = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
  readonly icon: 'send';
};

const restarts = /(^|[\s;&|"'(])(reboot|shutdown)\b/;
const removes = /\b(uninstall|pm clear)\b/;

export function riskOf(words: readonly string[], phone: string): Risk | undefined {
  const text = words.join(' ');
  if (restarts.test(text)) {
    return {
      title: `Restart or turn off ${phone}?`,
      message:
        'Android closes ADB when it restarts. Without root it has to be opened on the phone again.',
      confirmLabel: 'Send it',
      icon: 'send',
    };
  }
  if (removes.test(text)) {
    return {
      title: `Remove something from ${phone}?`,
      message: `This command removes an app or its data from ${phone}. It cannot be undone.`,
      confirmLabel: 'Send it',
      icon: 'send',
    };
  }
  return undefined;
}

const endsLogcat = /^(-d|-c|-g|-t.*|-S|-p|--clear|--dump|--statistics|--help)$/;
const liveInShell = /^\s*((su\s+-c\s+)?["']?)?(top|htop|watch|getevent|logcat|ping|ping6)\b(.*)$/s;
const endsByItself = /(^|\s)(-n\s*\d+|-b|-c\s*\d*|-d|-t\s*\d*|-p|-i|-l|--help)(\s|$)/;
const follows = /\btail\b.*\s-\w*f|\bam monitor\b/;

export function isLive(words: readonly string[]): boolean {
  const [program, ...rest] = words;
  if (program === 'logcat') return !rest.some((word) => endsLogcat.test(word));
  if (program !== 'shell') return false;
  if (rest.length === 0) return true;
  const command = rest.join(' ');
  if (follows.test(command)) return true;
  const [, , , , options] = liveInShell.exec(command) ?? [];
  return options !== undefined && !endsByItself.test(options) && !/[|;&]/.test(options);
}

export type StarterCommand = {
  readonly title: string;
  readonly text: string;
};

export const starterCommands: readonly StarterCommand[] = [
  {
    title: 'Model and Android version',
    text: 'shell getprop ro.product.model; getprop ro.build.version.release',
  },
  { title: 'Battery', text: 'shell dumpsys battery' },
  { title: 'Storage', text: 'shell df -h /data' },
  { title: 'Last 200 lines of the log', text: 'logcat -t 200' },
  {
    title: 'Running apps',
    text: 'shell "ps -A -o RSS,NAME | grep [.] | sort -rn | head -n 40"',
  },
  { title: 'Network addresses', text: 'shell ip address show' },
  { title: 'Time since the last restart', text: 'shell uptime' },
  { title: 'Restart', text: 'reboot' },
];

export const liveCommands = [
  { title: 'Shell of the phone', words: ['shell'] },
  { title: 'Log', words: ['logcat'] },
  { title: 'Busiest programs', words: ['shell', 'top'] },
] as const;
