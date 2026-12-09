// InitialsAvatar: initials on the primary-container tint (ref 1,
// top-right avatar). Children are never photographed in UI chrome;
// they get illustrated avatars or initials. An [imageSrc] (an
// illustrated avatar from the §6 set, via avatarSrcForId) replaces
// the initials; a failed image falls back to the initials face.
// States: default is the tinted circle with initials. Hover,
// pressed, focused and disabled do not apply (display only; wrap
// it in a button when it must open Me). Loading, empty and error do
// not apply; initials always derive from the name.
import { useState } from 'react';

export function InitialsAvatar({
  name,
  size = 'md',
  testId,
  imageSrc,
}: {
  /** Full name; initials come from the first two words. */
  name: string;
  size?: 'sm' | 'md' | 'lg';
  testId?: string;
  /** Illustrated avatar image; initials render when absent or failed. */
  imageSrc?: string;
}) {
  const [failed, setFailed] = useState(false);
  const initials = name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((w) => w[0] ?? '')
    .join('')
    .toUpperCase();
  const dimension =
    size === 'sm' ? 'calc(var(--spacing-lg) * 2)' : size === 'lg' ? 'calc(var(--spacing-xxl) * 2)' : 'var(--touch-min-target)';
  const fontSize =
    size === 'sm' ? 'var(--text-caption-size)' : size === 'lg' ? 'var(--text-title-size)' : 'var(--text-body-size)';
  if (imageSrc && !failed) {
    return (
      <img
        src={imageSrc}
        alt={name}
        data-testid={testId ?? 'illustrated-avatar'}
        onError={() => setFailed(true)}
        style={{
          width: dimension,
          height: dimension,
          borderRadius: 'var(--radius-pill)',
          objectFit: 'cover',
          flexShrink: 0,
          display: 'block',
        }}
      />
    );
  }
  return (
    <span
      data-testid={testId ?? 'initials-avatar'}
      aria-label={name}
      style={{
        width: dimension,
        height: dimension,
        borderRadius: 'var(--radius-pill)',
        background: 'var(--color-brandPrimaryContainer)',
        color: 'var(--color-brandPrimary)',
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        fontSize,
        fontWeight: 600,
        flexShrink: 0,
        userSelect: 'none',
      }}
    >
      {initials}
    </span>
  );
}
