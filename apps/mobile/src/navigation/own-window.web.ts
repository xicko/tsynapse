const mark = 'session-';

export const windowOf = (sessionId: string): string => `${mark}${sessionId}`;

export const isOwnWindow = (): boolean => window.name.startsWith(mark);
