import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react';

export const ACCESSIBILITY_STORAGE_KEY = 'eportfolio_accessibility_mode';

export type AccessibilityMode = 'default' | 'high-contrast';

interface AccessibilityContextValue {
  mode: AccessibilityMode;
  isHighContrast: boolean;
  toggleHighContrast: () => void;
  setMode: (mode: AccessibilityMode) => void;
}

const AccessibilityContext = createContext<AccessibilityContextValue | undefined>(undefined);

function readStoredMode(): AccessibilityMode {
  if (typeof window === 'undefined') return 'default';
  try {
    const raw = window.localStorage.getItem(ACCESSIBILITY_STORAGE_KEY);
    return raw === 'high-contrast' ? 'high-contrast' : 'default';
  } catch {
    return 'default';
  }
}

function applyModeToDocument(mode: AccessibilityMode) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  const body = document.body;

  if (mode === 'high-contrast') {
    root.setAttribute('data-accessibility', 'high-contrast');
    root.classList.add('a11y-high-contrast');
    body.classList.add('a11y-high-contrast');
  } else {
    root.removeAttribute('data-accessibility');
    root.classList.remove('a11y-high-contrast');
    body.classList.remove('a11y-high-contrast');
  }
}

export function AccessibilityProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<AccessibilityMode>(() => {
    const initial = readStoredMode();
    applyModeToDocument(initial);
    return initial;
  });

  useEffect(() => {
    applyModeToDocument(mode);
    try {
      window.localStorage.setItem(ACCESSIBILITY_STORAGE_KEY, mode);
    } catch {
      // Ignore storage errors (e.g. private browsing restrictions).
    }
  }, [mode]);

  const setMode = useCallback((next: AccessibilityMode) => {
    setModeState(next);
  }, []);

  const toggleHighContrast = useCallback(() => {
    setModeState((prev) => (prev === 'high-contrast' ? 'default' : 'high-contrast'));
  }, []);

  return (
    <AccessibilityContext.Provider
      value={{
        mode,
        isHighContrast: mode === 'high-contrast',
        toggleHighContrast,
        setMode,
      }}
    >
      {children}
    </AccessibilityContext.Provider>
  );
}

export function useAccessibility(): AccessibilityContextValue {
  const ctx = useContext(AccessibilityContext);
  if (!ctx) {
    throw new Error('useAccessibility must be used within an AccessibilityProvider');
  }
  return ctx;
}
