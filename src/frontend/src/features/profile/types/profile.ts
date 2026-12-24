import type { UserRole } from '../../auth/types/auth';

export interface Profile {
  user_id: number;
  email: string;
  role: UserRole;
  full_name: string;
  university: string;
  major: string;
  course: number | null;
  bio: string;
  avatar_url: string;
  updated_at: string;
}

export interface ProfileResponse {
  profile: Profile;
}

export interface UpdateProfilePayload {
  full_name: string;
  university?: string;
  major?: string;
  course?: number | null;
  bio?: string;
  avatar_url?: string;
}
