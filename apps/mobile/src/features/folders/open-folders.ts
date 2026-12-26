import { openOnTab } from '@/navigation/places';

export const openFolders = () => openOnTab({ pathname: '/storage', params: { tab: 'folders' } });
