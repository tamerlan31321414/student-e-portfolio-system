import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react';
import { motion } from 'framer-motion';
import { ApiError } from '../../../shared/api/client';
import { Badge, Button, Card, Input, Select } from '../../../shared/ui';
import { useAuth } from '../../auth';
import { getProfile, updateProfile } from '../api/profileApi';
import type { Profile, UpdateProfilePayload } from '../types/profile';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

interface ProfileFormValues {
  full_name: string;
  university: string;
  major: string;
  course: string;
  bio: string;
  avatar_url: string;
}

type ProfileFieldErrors = Partial<Record<keyof ProfileFormValues, string>>;

const EMPTY_FORM: ProfileFormValues = {
  full_name: '',
  university: '',
  major: '',
  course: '',
  bio: '',
  avatar_url: '',
};

const COURSE_OPTIONS = [
  { value: '1', label: '1st Year' },
  { value: '2', label: '2nd Year' },
  { value: '3', label: '3rd Year' },
  { value: '4', label: '4th Year' },
  { value: '5', label: '5th Year' },
  { value: '6', label: '6th Year' },
];

function profileToForm(profile: Profile): ProfileFormValues {
  return {
    full_name: profile.full_name ?? '',
    university: profile.university ?? '',
    major: profile.major ?? '',
    course: profile.course !== null && profile.course !== undefined ? String(profile.course) : '',
    bio: profile.bio ?? '',
    avatar_url: profile.avatar_url ?? '',
  };
}

function isValidHttpUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
}

function validateForm(values: ProfileFormValues): ProfileFieldErrors {
  const errors: ProfileFieldErrors = {};

  const fullName = values.full_name.trim();
  if (fullName.length < 2) {
    errors.full_name = 'Full name must contain at least 2 characters.';
  } else if (fullName.length > 255) {
    errors.full_name = 'Full name must not exceed 255 characters.';
  }

  if (values.university.trim().length > 255) {
    errors.university = 'University must not exceed 255 characters.';
  }

  if (values.major.trim().length > 255) {
    errors.major = 'Major must not exceed 255 characters.';
  }

  if (values.course !== '') {
    const parsedCourse = Number(values.course);
    if (!Number.isInteger(parsedCourse) || parsedCourse < 1 || parsedCourse > 6) {
      errors.course = 'Course must be an integer between 1 and 6.';
    }
  }

  if (values.bio.trim().length > 1000) {
    errors.bio = 'Bio must not exceed 1000 characters.';
  }

  const avatarUrl = values.avatar_url.trim();
  if (avatarUrl !== '') {
    if (avatarUrl.length > 500) {
      errors.avatar_url = 'Avatar URL must not exceed 500 characters.';
    } else if (!isValidHttpUrl(avatarUrl)) {
      errors.avatar_url = 'Avatar URL must be a valid http:// or https:// URL.';
    }
  }

  return errors;
}

function formatDate(isoString?: string): string {
  if (!isoString) return '—';
  const parsed = new Date(isoString);
  if (Number.isNaN(parsed.getTime())) return '—';
  return new Intl.DateTimeFormat('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
    .format(parsed)
    .toUpperCase();
}

function getInitials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return 'ST';
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

export function ProfilePage() {
  const { token } = useAuth();

  const [profile, setProfile] = useState<Profile | null>(null);
  const [form, setForm] = useState<ProfileFormValues>(EMPTY_FORM);
  const [fieldErrors, setFieldErrors] = useState<ProfileFieldErrors>({});

  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [isSaving, setIsSaving] = useState<boolean>(false);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [saveSuccess, setSaveSuccess] = useState<string | null>(null);

  const [avatarBroken, setAvatarBroken] = useState<boolean>(false);

  const fetchProfile = useCallback(async () => {
    if (!token) {
      setIsLoading(false);
      setLoadError('Authentication token is missing. Please sign in again.');
      return;
    }

    setIsLoading(true);
    setLoadError(null);

    try {
      const response = await getProfile(token);
      setProfile(response.profile);
      setForm(profileToForm(response.profile));
      setFieldErrors({});
      setAvatarBroken(false);
    } catch (err) {
      if (err instanceof ApiError) {
        setLoadError(err.message);
      } else {
        setLoadError('Unable to load profile. Please check that the backend API is running.');
      }
    } finally {
      setIsLoading(false);
    }
  }, [token]);

  useEffect(() => {
    void fetchProfile();
  }, [fetchProfile]);

  const isDirty = useMemo(() => {
    if (!profile) return false;
    const baseline = profileToForm(profile);
    return (
      form.full_name !== baseline.full_name ||
      form.university !== baseline.university ||
      form.major !== baseline.major ||
      form.course !== baseline.course ||
      form.bio !== baseline.bio ||
      form.avatar_url !== baseline.avatar_url
    );
  }, [profile, form]);

  function updateField<K extends keyof ProfileFormValues>(key: K, value: ProfileFormValues[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
    setSaveSuccess(null);
    setSubmitError(null);
    if (key === 'avatar_url') {
      setAvatarBroken(false);
    }
    if (fieldErrors[key]) {
      setFieldErrors((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
    }
  }

  function handleReset() {
    if (!profile) return;
    setForm(profileToForm(profile));
    setFieldErrors({});
    setSubmitError(null);
    setSaveSuccess(null);
    setAvatarBroken(false);
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitError(null);
    setSaveSuccess(null);

    const errors = validateForm(form);
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors);
      return;
    }

    if (!token) {
      setSubmitError('Authentication token is missing. Please sign in again.');
      return;
    }

    const payload: UpdateProfilePayload = {
      full_name: form.full_name.trim(),
      university: form.university.trim(),
      major: form.major.trim(),
      course: form.course === '' ? null : Number(form.course),
      bio: form.bio.trim(),
      avatar_url: form.avatar_url.trim(),
    };

    setIsSaving(true);
    try {
      const response = await updateProfile(token, payload);
      setProfile(response.profile);
      setForm(profileToForm(response.profile));
      setFieldErrors({});
      setAvatarBroken(false);
      setSaveSuccess('Profile changes have been saved.');
    } catch (err) {
      if (err instanceof ApiError) {
        setSubmitError(err.message);
      } else {
        setSubmitError('Unable to save profile. Please verify the backend API is reachable.');
      }
    } finally {
      setIsSaving(false);
    }
  }

  const trimmedAvatarUrl = form.avatar_url.trim();
  const canRenderAvatar = trimmedAvatarUrl !== '' && isValidHttpUrl(trimmedAvatarUrl) && !avatarBroken;

  const academicSummary = [
    form.university.trim(),
    form.major.trim(),
    form.course ? `Year ${form.course}` : '',
  ]
    .filter(Boolean)
    .join(' · ');

  return (
    <div className="space-y-8">
      {/* Editorial Header */}
      <header className="flex flex-col justify-between gap-4 border-b border-[var(--color-border)] pb-6 sm:flex-row sm:items-end">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">
              Section 05 // Profile
            </span>
            {profile?.role && <Badge variant="accent">{profile.role}</Badge>}
            {!isLoading && profile && (
              <Badge variant={isDirty ? 'neutral' : 'success'}>
                {isDirty ? 'Unsaved Changes' : 'Synced'}
              </Badge>
            )}
          </div>
          <h1 className="font-editorial mt-3 text-4xl leading-tight text-[var(--color-ink)] sm:text-5xl">
            Student Profile
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-relaxed text-[var(--color-ink-secondary)]">
            Maintain your institutional affiliation, academic specialization, course year, and
            public biography stored in your e-portfolio dossier.
          </p>
        </div>

        {profile && (
          <div className="shrink-0 text-left sm:text-right">
            <p className="font-mono-meta text-[var(--color-ink-muted)]">Last Updated</p>
            <p className="mt-1 font-mono text-xs text-[var(--color-ink)]">
              {formatDate(profile.updated_at)}
            </p>
          </div>
        )}
      </header>

      {/* Loading State */}
      {isLoading && (
        <Card index="01" title="Loading Dossier" subtitle="GET /api/profile">
          <div className="space-y-4 py-2" aria-busy="true" aria-live="polite">
            <div className="flex items-center gap-4">
              <div className="h-14 w-14 animate-pulse bg-[var(--color-surface-subtle)] border border-[var(--color-border)] rounded-[var(--radius-xs)]" />
              <div className="flex-1 space-y-2">
                <div className="h-4 w-48 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
                <div className="h-3 w-64 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
              </div>
            </div>
            <div className="grid grid-cols-1 gap-4 pt-2 sm:grid-cols-2">
              <div className="h-10 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
              <div className="h-10 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
              <div className="h-10 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
              <div className="h-10 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
            </div>
            <p className="font-mono-meta text-[var(--color-ink-muted)]">
              Retrieving profile record...
            </p>
          </div>
        </Card>
      )}

      {/* Initial Load Error State */}
      {!isLoading && loadError && (
        <div
          role="alert"
          className="border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] p-5 rounded-[var(--radius-sm)]"
        >
          <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
            <div className="space-y-1">
              <p className="font-mono-meta text-[var(--color-danger)]">Failed to load profile</p>
              <p className="text-sm text-[var(--color-danger)]">{loadError}</p>
            </div>
            <Button variant="secondary" size="sm" onClick={() => void fetchProfile()}>
              Retry
            </Button>
          </div>
        </div>
      )}

      {/* Loaded Content */}
      {!isLoading && !loadError && profile && (
        <div className="space-y-6">
          {/* Identity Summary Dossier */}
          <motion.div
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.32, ease: EDITORIAL_EASE }}
          >
            <Card
              index="01"
              title="Identity Dossier"
              subtitle="GET /api/profile"
              action={
                <span className="font-mono text-xs text-[var(--color-ink-muted)]">
                  ID #{String(profile.user_id).padStart(4, '0')}
                </span>
              }
              padded={false}
            >
              <div className="flex flex-col gap-5 p-5 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex items-center gap-4 min-w-0">
                  <div className="flex h-16 w-16 shrink-0 items-center justify-center overflow-hidden border border-[var(--color-border)] bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]">
                    {canRenderAvatar ? (
                      <img
                        src={trimmedAvatarUrl}
                        alt={form.full_name || profile.full_name}
                        onError={() => setAvatarBroken(true)}
                        className="h-full w-full object-cover"
                      />
                    ) : (
                      <span className="font-editorial text-2xl text-[var(--color-ink-secondary)]">
                        {getInitials(form.full_name || profile.full_name)}
                      </span>
                    )}
                  </div>

                  <div className="min-w-0 space-y-1">
                    <h2 className="truncate text-base font-medium text-[var(--color-ink)]">
                      {form.full_name.trim() || profile.full_name}
                    </h2>
                    <p className="truncate font-mono text-xs text-[var(--color-ink-muted)]">
                      {profile.email}
                    </p>
                    <p className="truncate text-xs text-[var(--color-ink-secondary)]">
                      {academicSummary || 'Academic affiliation not yet specified'}
                    </p>
                  </div>
                </div>

                <div className="flex shrink-0 flex-wrap items-center gap-2">
                  <Badge variant="accent">{profile.role}</Badge>
                  {form.course && <Badge variant="neutral">Course {form.course}</Badge>}
                </div>
              </div>
            </Card>
          </motion.div>

          {/* Profile Edit Form */}
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.36, delay: 0.05, ease: EDITORIAL_EASE }}
          >
            <Card index="02" title="Edit Profile Information" subtitle="PUT /api/profile">
              {saveSuccess && (
                <div
                  role="status"
                  className="mb-5 flex flex-wrap items-center justify-between gap-2 border border-[var(--color-success-border)] bg-[var(--color-success-bg)] px-4 py-3 text-xs text-[var(--color-success)] rounded-[var(--radius-xs)]"
                >
                  <span>{saveSuccess}</span>
                  <span className="font-mono text-[11px]">
                    UPDATED {formatDate(profile.updated_at)}
                  </span>
                </div>
              )}

              {submitError && (
                <div
                  role="alert"
                  className="mb-5 border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] px-4 py-3 text-xs text-[var(--color-danger)] rounded-[var(--radius-xs)]"
                >
                  {submitError}
                </div>
              )}

              <form onSubmit={handleSubmit} noValidate className="space-y-5">
                <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
                  <Input
                    id="full_name"
                    name="full_name"
                    label="Full Name"
                    hint="REQUIRED · 2–255"
                    type="text"
                    required
                    maxLength={255}
                    autoComplete="name"
                    value={form.full_name}
                    onChange={(e) => updateField('full_name', e.target.value)}
                    error={fieldErrors.full_name}
                    placeholder="Murat Tamerlan"
                  />

                  <Input
                    id="university"
                    name="university"
                    label="University"
                    hint="OPTIONAL · MAX 255"
                    type="text"
                    maxLength={255}
                    value={form.university}
                    onChange={(e) => updateField('university', e.target.value)}
                    error={fieldErrors.university}
                    placeholder="Astana IT University"
                  />

                  <Input
                    id="major"
                    name="major"
                    label="Major / Program"
                    hint="OPTIONAL · MAX 255"
                    type="text"
                    maxLength={255}
                    value={form.major}
                    onChange={(e) => updateField('major', e.target.value)}
                    error={fieldErrors.major}
                    placeholder="Software Engineering"
                  />

                  <Select
                    id="course"
                    name="course"
                    label="Course Year"
                    hint="OPTIONAL · 1–6"
                    value={form.course}
                    onChange={(e) => updateField('course', e.target.value)}
                    error={fieldErrors.course}
                  >
                    <option value="">Not specified</option>
                    {COURSE_OPTIONS.map((opt) => (
                      <option key={opt.value} value={opt.value}>
                        {opt.label}
                      </option>
                    ))}
                  </Select>
                </div>

                <Input
                  id="avatar_url"
                  name="avatar_url"
                  label="Avatar URL"
                  hint="HTTP(S) · MAX 500"
                  type="url"
                  maxLength={500}
                  value={form.avatar_url}
                  onChange={(e) => updateField('avatar_url', e.target.value)}
                  error={fieldErrors.avatar_url}
                  placeholder="https://example.com/avatars/student.png"
                />

                {/* Bio Textarea */}
                <div className="space-y-1.5">
                  <div className="flex items-baseline justify-between gap-2">
                    <label
                      htmlFor="bio"
                      className="font-mono-meta text-[var(--color-ink-secondary)]"
                    >
                      Bio
                    </label>
                    <span
                      className={[
                        'font-mono text-[11px]',
                        form.bio.trim().length > 1000
                          ? 'text-[var(--color-danger)]'
                          : 'text-[var(--color-ink-muted)]',
                      ].join(' ')}
                    >
                      {form.bio.length} / 1000
                    </span>
                  </div>
                  <textarea
                    id="bio"
                    name="bio"
                    rows={4}
                    maxLength={1000}
                    value={form.bio}
                    onChange={(e) => updateField('bio', e.target.value)}
                    placeholder="Briefly describe your academic focus, research interests, and career goals."
                    className={[
                      'block w-full px-3 py-2.5 text-sm bg-[var(--color-surface)] text-[var(--color-ink)]',
                      'border rounded-[var(--radius-xs)] placeholder:text-[var(--color-ink-muted)]',
                      'transition-colors duration-[var(--duration-fast)] resize-y',
                      'focus:outline-none focus:border-[var(--color-border-strong)]',
                      fieldErrors.bio
                        ? 'border-[var(--color-danger)]'
                        : 'border-[var(--color-border)]',
                    ].join(' ')}
                  />
                  {fieldErrors.bio && (
                    <p role="alert" className="text-xs text-[var(--color-danger)]">
                      {fieldErrors.bio}
                    </p>
                  )}
                </div>

                {/* Form Actions */}
                <div className="flex flex-col-reverse items-stretch justify-between gap-3 border-t border-[var(--color-border)] pt-5 sm:flex-row sm:items-center">
                  <p className="font-mono text-[11px] text-[var(--color-ink-muted)]">
                    Updating full name also synchronizes your account record.
                  </p>
                  <div className="flex items-center gap-2.5">
                    <Button
                      type="button"
                      variant="secondary"
                      size="md"
                      disabled={!isDirty || isSaving}
                      onClick={handleReset}
                    >
                      Reset
                    </Button>
                    <Button
                      type="submit"
                      variant="primary"
                      size="md"
                      loading={isSaving}
                      loadingText="Saving..."
                      disabled={!isDirty || isSaving}
                      trailingArrow
                    >
                      Save Profile
                    </Button>
                  </div>
                </div>
              </form>
            </Card>
          </motion.div>
        </div>
      )}
    </div>
  );
}
