import { requestAny } from '@/shared/api';
import type { Projects } from '../model/types';

export const fetchProjects = () => requestAny<Projects>('/api/projects');
