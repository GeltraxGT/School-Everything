// Lavender component library ("Soft Lavender Campus", CHANGES §2.2).
// Every component is built only from generated token CSS variables:
// colours, spacing, radii, type, motion and the floating shadow.
// Cards are flat (radius 22, no shadow) except floating elements
// (nav pills, sheets), which use the token shadow. Type is Hanken
// Grotesk via the bundled woff2 in index.css.
import './ui-lavender.css';

export { TintScaffold } from './TintScaffold';
export { ObjectCard } from './ObjectCard';
export { HeroPromoCard } from './HeroPromoCard';
export { FeedCard } from './FeedCard';
export { illustrations, illustrationSrc, avatarSrcForId, IllustrationImg } from './illustrations';
export { RoundIconButton } from './RoundIconButton';
export { InitialsAvatar } from './InitialsAvatar';
export { FloatingPillNav } from './FloatingPillNav';
export { GlassPillNav } from './GlassPillNav';
export type { GlassPillNavItem } from './GlassPillNav';
export { VerticalStepper } from './VerticalStepper';
export { WizardSheet } from './WizardSheet';
export { PreviewWithSheet } from './PreviewWithSheet';
export { ActionDock } from './ActionDock';
export { SettingsRow } from './SettingsRow';
export type { SettingsStepper } from './SettingsRow';
export { EditorialTabs } from './EditorialTabs';
export { CapsList } from './CapsList';
export type { CapsListRow } from './CapsList';
export { CountTabs, formatCount } from './CountTabs';
export { ChipRail } from './ChipRail';
export { MasonryGrid } from './MasonryGrid';
export { SearchScope } from './SearchScope';
export type { ActionItem, ChipItem, NavItem, StepperStep, TabItem, Tone } from './types';
