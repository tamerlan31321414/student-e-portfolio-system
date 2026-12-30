export type AchievementCategory =
  | 'academic'
  | 'competition'
  | 'certification'
  | 'project'
  | 'research'
  | 'extracurricular'
  | 'other';

export type AchievementVisibility = 'public' | 'private';

export const ACHIEVEMENT_CATEGORIES: readonly AchievementCategory[] = [
  'academic',
  'competition',
  'certification',
  'project',
  'research',
  'extracurricular',
  'other',
] as const;

export const ACHIEVEMENT_CATEGORY_LABELS: Record<AchievementCategory, string> = {
  academic: 'Academic',
  competition: 'Competition',
  certification: 'Certification',
  project: 'Project',
  research: 'Research',
  extracurricular: 'Extracurricular',
  other: 'Other',
};

export interface AchievementFile {
  id: number;
  achievement_id: number;
  file_name: string;
  content_type: string;
  size_bytes: number;
  url: string;
  created_at: string;
}

export interface Achievement {
  id: number;
  user_id: number;
  title: string;
  category: AchievementCategory;
  description: string;
  date: string;
  organization: string;
  visibility: AchievementVisibility;
  files: AchievementFile[];
  created_at: string;
  updated_at: string;
}

export interface AchievementFilters {
  category?: AchievementCategory | '';
  visibility?: AchievementVisibility | '';
  search?: string;
}

export interface AchievementPayload {
  title: string;
  category: AchievementCategory;
  description?: string;
  date: string;
  organization?: string;
  visibility?: AchievementVisibility;
}

export type CreateAchievementPayload = AchievementPayload;
export type UpdateAchievementPayload = AchievementPayload;

export interface AchievementListResponse {
  achievements: Achievement[];
  total: number;
}

export interface AchievementResponse {
  achievement: Achievement;
}

export interface DeleteAchievementResponse {
  message: string;
}
