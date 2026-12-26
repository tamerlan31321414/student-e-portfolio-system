import { apiRequest } from '../../../shared/api/client';
import type {
  AchievementFilters,
  AchievementListResponse,
  AchievementResponse,
  CreateAchievementPayload,
  DeleteAchievementResponse,
  UpdateAchievementPayload,
} from '../types/achievement';

export function getAchievements(
  token: string,
  filters?: AchievementFilters
): Promise<AchievementListResponse> {
  const params = new URLSearchParams();

  if (filters?.category) {
    params.set('category', filters.category);
  }
  if (filters?.visibility) {
    params.set('visibility', filters.visibility);
  }
  if (filters?.search?.trim()) {
    params.set('search', filters.search.trim());
  }

  const query = params.toString();
  const path = query ? `/achievements?${query}` : '/achievements';

  return apiRequest<AchievementListResponse>(path, {
    method: 'GET',
    token,
  });
}

export function getAchievementById(token: string, id: number): Promise<AchievementResponse> {
  return apiRequest<AchievementResponse>(`/achievements/${id}`, {
    method: 'GET',
    token,
  });
}

export function createAchievement(
  token: string,
  payload: CreateAchievementPayload
): Promise<AchievementResponse> {
  return apiRequest<AchievementResponse>('/achievements', {
    method: 'POST',
    token,
    body: JSON.stringify(payload),
  });
}

export function updateAchievement(
  token: string,
  id: number,
  payload: UpdateAchievementPayload
): Promise<AchievementResponse> {
  return apiRequest<AchievementResponse>(`/achievements/${id}`, {
    method: 'PUT',
    token,
    body: JSON.stringify(payload),
  });
}

export function deleteAchievement(token: string, id: number): Promise<DeleteAchievementResponse> {
  return apiRequest<DeleteAchievementResponse>(`/achievements/${id}`, {
    method: 'DELETE',
    token,
  });
}

export const achievementsApi = {
  getAchievements,
  getAchievementById,
  createAchievement,
  updateAchievement,
  deleteAchievement,
};
