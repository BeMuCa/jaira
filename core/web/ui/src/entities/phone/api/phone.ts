import { request } from '@/shared/api';
import type { PhoneInfo } from '../model/types';

export const fetchPhone = () => request<PhoneInfo>('/api/phone');
