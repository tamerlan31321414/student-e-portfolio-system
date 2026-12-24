import { apiRequest } from '../../../shared/api/client';
import type { ProfileResponse, UpdateProfilePayload } from '../types/profile';

export function getProfile(token: string): Promise<ProfileResponse> {
  return apiRequest<ProfileResponse>('/profile', {
    method: 'GET',
    token,
  });
}

export function updateProfile(
  token: string,
  payload: UpdateProfilePayload
): Promise<ProfileResponse> {
  return apiRequest<ProfileResponse>('/profile', {
    method: 'PUT',
    token,
    body: JSON.stringify(payload),
  });
}

export const profileApi = {
  getProfile,
  updateProfile,
};
