import { apiUrl } from '@tsynapse/api';

const shareable = /^image\/(?:png|jpeg)$/;

export const isShareable = (mediaType: string) => shareable.test(mediaType);

export const clipAddress = (hubUrl: string, clipId: string, what: 'picture' | 'thumbnail') =>
  `${apiUrl(hubUrl)}/clips/${clipId}/${what}`;
