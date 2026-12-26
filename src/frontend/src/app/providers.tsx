import type { ReactNode } from 'react';
import { BrowserRouter } from 'react-router-dom';
import { MotionConfig } from 'framer-motion';
import { AuthProvider } from '../features/auth';
import { AccessibilityProvider, useAccessibility } from '../shared/ui';

function AccessibleMotionConfig({ children }: { children: ReactNode }) {
  const { isHighContrast } = useAccessibility();

  return (
    <MotionConfig reducedMotion={isHighContrast ? 'always' : 'user'}>{children}</MotionConfig>
  );
}

export function AppProviders({ children }: { children: ReactNode }) {
  return (
    <BrowserRouter>
      <AccessibilityProvider>
        <AccessibleMotionConfig>
          <AuthProvider>{children}</AuthProvider>
        </AccessibleMotionConfig>
      </AccessibilityProvider>
    </BrowserRouter>
  );
}
