import { router } from 'expo-router';

export function openFileSearch(words = ''): void {
  router.push({ pathname: '/find', params: words ? { q: words } : {} });
}
