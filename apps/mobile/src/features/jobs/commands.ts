import { t } from '@lingui/core/macro';
import type { Job, JobCommand } from '@tsynapse/api';
import {
  Archive,
  Brush,
  CircleArrowUp,
  Database,
  Download,
  Globe,
  Hammer,
  Lightbulb,
  Lock,
  Music,
  Play,
  Power,
  RotateCw,
  Server,
  Square,
  Upload,
} from '@tamagui/lucide-icons';

export type IconName = NonNullable<JobCommand['icon']>;

export const commandIcons = {
  play: { icon: Play, label: t`Play` },
  restart: { icon: RotateCw, label: t`Restart` },
  stop: { icon: Square, label: t`Stop` },
  power: { icon: Power, label: t`Power` },
  server: { icon: Server, label: t`Server` },
  database: { icon: Database, label: t`Database` },
  globe: { icon: Globe, label: t`Website` },
  backup: { icon: Archive, label: t`Backup` },
  download: { icon: Download, label: t`Download` },
  upload: { icon: Upload, label: t`Upload` },
  update: { icon: CircleArrowUp, label: t`Update` },
  clean: { icon: Brush, label: t`Clean up` },
  build: { icon: Hammer, label: t`Build` },
  light: { icon: Lightbulb, label: t({ message: 'Light', context: 'a lamp' }) },
  music: { icon: Music, label: t`Music` },
  lock: { icon: Lock, label: t`Lock` },
} as const satisfies Record<IconName, { readonly icon: typeof Play; readonly label: string }>;

export const iconNames = Object.keys(commandIcons) as readonly IconName[];

const hints: readonly (readonly [RegExp, IconName])[] = [
  [/\b(restart|reload|restart-service)\b/i, 'restart'],
  [/\b(shutdown|reboot|poweroff)\b/i, 'power'],
  [/\b(stop|kill|pkill|killall|stop-process)\b/i, 'stop'],
  [/\b(backup|restic|borg|tar)\b/i, 'backup'],
  [/\b(upgrade|update|winget|topgrade)\b/i, 'update'],
  [/\b(prune|clean|rm|remove-item)\b/i, 'clean'],
  [/\b(psql|mysql|sqlite3|pg_dump|redis-cli)\b/i, 'database'],
  [/\b(git pull|wget|curl|yt-dlp)\b/i, 'download'],
  [/\b(rsync|scp|git push|rclone)\b/i, 'upload'],
  [/\b(make|build|cargo|gradle)\b/i, 'build'],
];

const ends =
  /\b(rm|rmdir|shutdown|reboot|poweroff|halt|kill|pkill|killall|prune|drop|truncate|dd|mkfs|del|remove-item|stop-process|stop-computer|restart-computer|reset --hard)\b/i;

export const guessIcon = (line: string): IconName =>
  hints.find(([pattern]) => pattern.test(line))?.[1] ?? 'play';

export const mayDestroy = (line: string): boolean => ends.test(line);

const known: Readonly<Partial<Record<string, { readonly icon: typeof Play }>>> = commandIcons;

export const iconOf = (command: JobCommand | undefined) =>
  known[command?.icon ?? 'play']?.icon ?? Play;

type Timed = Pick<Job, 'kind' | 'schedule'>;

export const isCommand = ({ kind }: Pick<Job, 'kind'>): boolean => kind === 'command';
export const isPressed = (job: Timed): boolean => isCommand(job) && job.schedule === '';

export const commandsOn = (jobs: readonly Job[], nodeId: string): readonly Job[] =>
  jobs
    .filter(({ parameters }) => parameters.command?.nodeId === nodeId)
    .sort((first, second) => first.name.localeCompare(second.name));
