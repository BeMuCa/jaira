import { request } from '@/shared/api';
import type { Projects } from '../model/types';

export const fetchProjects = () => request<Projects>('/api/projects');
