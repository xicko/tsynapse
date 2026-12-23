import { apiUrl } from '@tsynapse/api';

const addressOf = (hubUrl: string, fileId: string, what: string) =>
  `${apiUrl(hubUrl)}/files/${fileId}/${what}`;

export const viewAddress = (hubUrl: string, fileId: string) => addressOf(hubUrl, fileId, 'view');

export const thumbnailAddress = (hubUrl: string, fileId: string) =>
  addressOf(hubUrl, fileId, 'thumbnail');
