import type { Clip, Note, Notification, NotificationSender, PinnedClip } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, listOf, words } from './basics.ts';

const fromLaptop = { deviceId: 'laptop', deviceName: 'laptop' };

const writers = ['server', 'server', 'phone', 'laptop', 'laptop', 'laptop', 'desktop', 'gone'];

const writerOf = (index: number) => {
  const deviceId = writers[index % writers.length] ?? 'laptop';
  return { deviceId, deviceName: `${deviceId}.example.test` };
};

const said = [
  'Yes, since eight.',
  'Is the backup done?',
  words.repeat(3),
  'Ok',
  'Read this tonight: https://example.com/guides/a-long-read?from=phone',
  `${words}Can you look at it tonight?`,
  'The parcel is at the door.',
];

const noteOf = (index: number): Note => ({
  id: idOf(499 - index),
  ...writerOf(index),
  createdAt: at(-25 * (index + 1)),
  body: said[index % said.length] ?? words,
});

const notificationOf = (index: number): Notification => ({
  id: idOf(599 - index),
  deviceId: 'phone',
  platform: 'android',
  appId: `com.example.app${index % 5}`,
  appName: `App ${index % 5}`,
  ...(index % 5 === 0 ? { channelId: 'weather_daily', channelName: 'Daily forecast' } : {}),
  title: `Message ${index}`,
  body: words.repeat(1 + (index % 4)),
  postedAt: at(-12 * (index + 1)),
});

const clipOf = (index: number): Clip => ({
  id: idOf(699 - index),
  ...fromLaptop,
  copiedAt: at(-9 * (index + 1)),
  expiresAt: at(1_440 - 9 * (index + 1)),
  text: words.repeat(1 + (index % 3)),
});

const copiedPicture: Clip = {
  ...clipOf(0),
  id: idOf(699),
  text: '',
  expiresAt: at(51),
  picture: { mediaType: 'image/png', sizeBytes: 1_840_000, width: 2560, height: 1440 },
};

const pinOf = (index: number): PinnedClip => ({
  id: idOf(720 + index),
  ...fromLaptop,
  pinnedAt: at(-900 * (index + 1)),
  text: `Pinned words ${index + 1}`,
});

const senderOf = (deviceId: string, state: NotificationSender['state']): NotificationSender => ({
  deviceId,
  state,
  stateSince: at(-900),
  lastHeardAt: at(-2),
  lastShownAt: at(-12),
  leftOut: 0,
  waiting: 0,
});

export const messageAnswers = {
  '/notes': { items: listOf(20, noteOf) },
  '/clips': { items: [copiedPicture, ...listOf(20, clipOf).slice(1)] },
  '/clips/latest': copiedPicture,
  '/clips/pins': { items: listOf(3, pinOf) },
  '/notifications': { items: listOf(30, notificationOf) },
  '/notifications/{notificationId}': notificationOf(0),
  '/notification-rules': {
    items: [
      { id: idOf(730), kind: 'app', pattern: 'com.example.game', createdAt: at(-900) },
      { id: idOf(731), kind: 'text', pattern: 'Sale', createdAt: at(-800), deviceId: 'phone' },
      {
        id: idOf(732),
        kind: 'channel',
        pattern: 'com.example.app0',
        appName: 'App 0',
        channelId: 'weather_daily',
        channelName: 'Daily forecast',
        onlyCollects: true,
        createdAt: at(-700),
      },
    ],
  },
  '/unopened-notification-kinds': {
    days: 30,
    items: [
      {
        platform: 'android',
        appId: 'com.example.app0',
        appName: 'App 0',
        channelId: 'weather_daily',
        channelName: 'Daily forecast',
        deviceIds: ['phone'],
        came: 58,
        rang: 58,
        swiped: 51,
        taken: 7,
        example: 'Sampletown 14°, rain from noon',
      },
      {
        platform: 'android',
        appId: 'com.example.player',
        appName: 'Player',
        deviceIds: ['phone'],
        came: 23,
        rang: 4,
        swiped: 23,
        taken: 0,
        example: 'New songs for you',
      },
      {
        platform: 'android',
        appId: 'com.example.app1',
        appName: 'App 1',
        channelId: 'traffic',
        channelName: 'Traffic',
        withText: 'Sampletown',
        deviceIds: ['phone'],
        came: 12,
        rang: 12,
        swiped: 12,
        taken: 0,
        example: 'Slow traffic in Sampletown',
      },
    ],
  },
  '/notification-senders': {
    items: [
      senderOf('phone', 'ok'),
      { ...senderOf('server', 'ok'), codesHidden: true },
      senderOf('laptop', 'no-access'),
    ],
  },
  '/notification-summary-apps': {
    items: [
      { appId: 'com.example.chat', appName: 'Chat', platform: 'android', sent: true },
      { appId: 'com.example.mail', appName: 'Mail', platform: 'macos', sent: false },
      {
        appId: 'com.example.gallery',
        appName: 'Gallery',
        platform: 'android',
        sent: false,
        leftOutFor: 'unlisted',
      },
      {
        appId: 'com.example.savings',
        appName: 'Savings',
        platform: 'android',
        sent: false,
        leftOutFor: 'money',
      },
    ],
  },
  '/message-computers': {
    items: [
      { deviceId: 'laptop', readAt: at(-6) },
      { deviceId: 'server', readAt: at(-9) },
    ],
  },
  '/announcements': {
    items: [
      {
        id: idOf(740),
        key: 'job',
        category: 'jobs',
        announcedAt: at(-40),
        title: 'Stand up',
        body: 'Stretch your legs',
      },
    ],
  },
  '/withdrawn-messages': { items: [] },
} satisfies Partial<EveryAnswer>;
