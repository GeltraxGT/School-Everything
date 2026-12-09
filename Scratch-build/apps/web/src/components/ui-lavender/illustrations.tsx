// Generated §6 illustrations (CHANGES.md §6, "Soft Lavender
// Campus"). Same filenames as apps/mobile/assets/illustrations/.
// The images were generated with the §6 style blocks; the tool
// cannot output true transparency, so the object renders and
// line illustrations sit on a plain very light lavender / white
// background instead of alpha.
//
// Avatars are fresh illustrations from the §6.4 prompt, never
// generated from a real child's photo. They are assigned by a
// deterministic hash of the user id, so the same id gets the
// same avatar on both surfaces. The hash here must stay in sync
// with `avatarAssetForId` in
// `apps/mobile/lib/core/ui/illustrations.dart`: djb2 over the
// UTF-16 code units, modulo 12, plus one.
export function illustrationSrc(file: string): string {
  return `/illustrations/${file}`;
}

export function avatarSrcForId(id: string): string {
  let hash = 5381;
  for (let i = 0; i < id.length; i++) {
    hash = ((hash << 5) + hash + id.charCodeAt(i)) & 0x7fffffff;
  }
  const index = (hash % 12) + 1;
  return illustrationSrc(`avatar-${String(index).padStart(2, '0')}.png`);
}

export const illustrations = {
  fees: 'obj-fees.png',
  attendance: 'obj-attendance.png',
  results: 'obj-results.png',
  homework: 'obj-homework.png',
  timetable: 'obj-timetable.png',
  library: 'obj-library.png',
  transport: 'obj-transport.png',
  hostel: 'obj-hostel.png',
  canteen: 'obj-canteen.png',
  messages: 'obj-messages.png',
  facilities: 'obj-facilities.png',
  onboarding: 'line-onboarding.png',
  linkChild: 'line-link-child.png',
  outPass: 'line-outpass.png',
  emptyMessages: 'line-empty-messages.png',
  noPermission: 'line-no-permission.png',
  offline: 'line-offline.png',
  heroPtm: 'hero-ptm.png',
  heroAnnualDay: 'hero-annual-day.png',
  heroSportsDay: 'hero-sports-day.png',
  heroExamWeek: 'hero-exam-week.png',
  heroFeeReminder: 'hero-fee-reminder.png',
} as const;

/** An illustration image with a fixed height, kept inside its box. */
export function IllustrationImg({
  src,
  alt,
  height = 120,
  testId,
}: {
  src: string;
  alt: string;
  height?: number;
  testId?: string;
}) {
  return (
    <img
      src={src}
      alt={alt}
      data-testid={testId}
      style={{ height, width: 'auto', maxWidth: '100%', objectFit: 'contain', display: 'block' }}
    />
  );
}
