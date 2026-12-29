import { apiUrl } from '@tsynapse/api';

import type { Spot } from './spot';

type More = Readonly<Record<string, string>>;

const addressOf = (hubUrl: string, what: string, spot: Spot, more: More = {}): string =>
  `${apiUrl(hubUrl)}/explorer/${what}?${new URLSearchParams({ ...spot, ...more }).toString()}`;

export const downloadAddress = (hubUrl: string, spot: Spot) => addressOf(hubUrl, 'content', spot);

export const viewAddress = (hubUrl: string, spot: Spot) =>
  addressOf(hubUrl, 'content', spot, { view: 'true' });

export const thumbnailAddress = (hubUrl: string, spot: Spot, changedAt: string | undefined) =>
  addressOf(hubUrl, 'thumbnail', spot, changedAt === undefined ? {} : { version: changedAt });
