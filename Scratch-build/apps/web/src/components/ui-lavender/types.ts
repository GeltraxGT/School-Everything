// Shared prop shapes for the lavender component library.
// One file per component; this module holds only the shapes two or
// more components share, so a tab, chip or stepper step means the
// same thing everywhere it appears.

import type { ReactNode } from 'react';

export type Tone = 'default' | 'success' | 'warning' | 'danger' | 'info';

/** One item in a pill nav. `icon` is caller-supplied SVG or text. */
export interface NavItem {
  id: string;
  label: string;
  icon?: ReactNode;
  href?: string;
  active?: boolean;
}

/** One tab in EditorialTabs / CountTabs. */
export interface TabItem {
  id: string;
  label: string;
  /** Pre-formatted count ("118.6K") or a raw number (formatted en-IN). */
  count?: string | number;
}

/** One chip in ChipRail. `thumb` is a small round visual, usually an InitialsAvatar. */
export interface ChipItem {
  id: string;
  label: string;
  count?: string | number;
  thumb?: ReactNode;
}

/** One step in VerticalStepper. */
export interface StepperStep {
  id: string;
  label: string;
  status: 'done' | 'active' | 'todo';
  /** Short sub-status under the active step, e.g. "Waiting for SMS". */
  substatus?: string;
}

/** One round labelled action in ActionDock. */
export interface ActionItem {
  id: string;
  label: string;
  icon: ReactNode;
  onClick?: () => void;
  disabled?: boolean;
}
