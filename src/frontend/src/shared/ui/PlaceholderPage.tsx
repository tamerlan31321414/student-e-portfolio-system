import { useNavigate } from 'react-router-dom';
import { Badge } from './Badge';
import { Button } from './Button';
import { Card } from './Card';

export interface PlaceholderPageProps {
  index: string;
  ticket: string;
  title: string;
  description: string;
  endpoints: string[];
  plannedFields: string[];
}

export function PlaceholderPage({
  index,
  ticket,
  title,
  description,
  endpoints,
  plannedFields,
}: PlaceholderPageProps) {
  const navigate = useNavigate();

  return (
    <div className="space-y-8">
      <header className="border-b border-[var(--color-border)] pb-6">
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="font-mono-meta text-[var(--color-ink-muted)]">Section {index}</span>
          <Badge variant="accent">{ticket}</Badge>
          <Badge variant="neutral">In Queue</Badge>
        </div>
        <h1 className="font-editorial mt-3 text-4xl leading-tight text-[var(--color-ink)] sm:text-5xl">
          {title}
        </h1>
        <p className="mt-2 max-w-2xl text-sm leading-relaxed text-[var(--color-ink-secondary)]">
          {description}
        </p>
      </header>

      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        <Card index="A" title="Contract Endpoints" subtitle="docs/API_CONTRACT.md">
          <ul className="divide-y divide-[var(--color-border)]">
            {endpoints.map((ep) => (
              <li key={ep} className="py-2.5 first:pt-0 last:pb-0">
                <code className="font-mono text-xs text-[var(--color-ink)]">{ep}</code>
              </li>
            ))}
          </ul>
        </Card>

        <Card index="B" title="Planned Schema Fields" subtitle="Strict snake_case contract">
          <div className="flex flex-wrap gap-2">
            {plannedFields.map((field) => (
              <Badge key={field} variant="neutral">
                {field}
              </Badge>
            ))}
          </div>
        </Card>
      </div>

      <div className="flex items-center justify-between border-t border-[var(--color-border)] pt-6">
        <p className="font-mono text-xs text-[var(--color-ink-muted)]">
          Module scaffolded under feature-based architecture.
        </p>
        <Button variant="secondary" size="sm" onClick={() => navigate('/dashboard')}>
          Return to Dashboard
        </Button>
      </div>
    </div>
  );
}
