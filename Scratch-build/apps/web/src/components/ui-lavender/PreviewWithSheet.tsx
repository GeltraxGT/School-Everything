// PreviewWithSheet: preview on the tint with a draggable white
// bottom sheet (ref 5). The sheet holds settings rows and a pinned
// primary action; drag the handle down past the snap point to
// dismiss, or use the Done control.
// States: default is preview plus open sheet. Hover and pressed
// apply to the drag handle and the Done control. Focused shows the
// token outline on both. Disabled does not apply to the sheet
// itself; the pinned action owns its own disabled state. Loading
// renders the shared Skeleton in the preview slot when `loading`.
// Empty and error do not apply; the parent owns them for the
// previewed document.
import { useRef, useState, type ReactNode } from 'react';
import { Skeleton } from '../ui';

export function PreviewWithSheet({
  preview,
  sheetTitle,
  children,
  primaryAction,
  loading,
  open: controlledOpen,
  defaultOpen = true,
  onClose,
  testId,
}: {
  /** The preview itself: a document, image or capture. */
  preview: ReactNode;
  sheetTitle?: string;
  /** Sheet content, usually SettingsRows. */
  children: ReactNode;
  /** Pinned primary action at the bottom of the sheet. */
  primaryAction?: ReactNode;
  loading?: boolean;
  open?: boolean;
  defaultOpen?: boolean;
  onClose?: () => void;
  testId?: string;
}) {
  const [internalOpen, setInternalOpen] = useState(defaultOpen);
  const open = controlledOpen ?? internalOpen;
  const [dragY, setDragY] = useState(0);
  const dragStart = useRef<{ y: number; height: number } | null>(null);
  const sheetRef = useRef<HTMLDivElement>(null);

  const close = () => {
    setDragY(0);
    if (controlledOpen === undefined) setInternalOpen(false);
    onClose?.();
  };

  return (
    <div
      data-testid={testId ?? 'preview-with-sheet'}
      style={{ background: 'var(--color-surfaceBg)', borderRadius: 'var(--radius-card)', padding: 'var(--spacing-lg)', position: 'relative', overflow: 'hidden' }}
    >
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 'var(--spacing-sm)' }}>
        <button
          type="button"
          onClick={close}
          data-testid="preview-sheet-done"
          className="lv-interactive lv-hoverable"
          style={{
            border: 'none',
            background: 'var(--color-surfaceSurface)',
            color: 'var(--color-textTextPrimary)',
            borderRadius: 'var(--radius-pill)',
            padding: 'var(--spacing-sm) var(--spacing-lg)',
            fontWeight: 600,
            cursor: 'pointer',
            minHeight: 'var(--touch-min-target)',
          }}
        >
          Done
        </button>
      </div>
      <div
        data-testid="preview-area"
        style={{ background: 'var(--color-surfaceSurface)', borderRadius: 'var(--radius-card)', padding: 'var(--spacing-lg)', minHeight: 'calc(var(--spacing-xxxl) * 4)' }}
      >
        {loading ? <Skeleton lines={5} /> : preview}
      </div>
      {open ? (
        <div
          ref={sheetRef}
          data-testid="preview-sheet"
          role="dialog"
          aria-label={sheetTitle ?? 'Settings'}
          style={{
            background: 'var(--color-surfaceSurface)',
            borderRadius: 'var(--radius-sheet) var(--radius-sheet) 0 0',
            boxShadow: 'var(--shadow)',
            padding: 'var(--spacing-md) calc(var(--spacing-lg) + var(--spacing-xs)) var(--spacing-lg)',
            marginTop: 'var(--spacing-lg)',
            transform: dragY ? `translateY(${dragY}px)` : undefined,
            transition: dragY ? 'none' : `transform var(--motion-push) var(--motion-easing)`,
          }}
        >
          <div
            data-testid="preview-sheet-handle"
            role="slider"
            aria-label="Drag sheet to dismiss"
            aria-valuenow={Math.round(dragY)}
            aria-valuemin={0}
            aria-valuemax={sheetRef.current?.offsetHeight ?? 0}
            tabIndex={0}
            onKeyDown={(e) => {
              if (e.key === 'Escape') close();
            }}
            onPointerDown={(e) => {
              dragStart.current = { y: e.clientY, height: sheetRef.current?.offsetHeight ?? 0 };
              (e.target as HTMLElement).setPointerCapture(e.pointerId);
            }}
            onPointerMove={(e) => {
              if (!dragStart.current) return;
              setDragY(Math.max(0, e.clientY - dragStart.current.y));
            }}
            onPointerUp={() => {
              if (!dragStart.current) return;
              const threshold = dragStart.current.height / 3;
              const dy = dragY;
              dragStart.current = null;
              if (dy > threshold) close();
              else setDragY(0);
            }}
            className="lv-interactive"
            style={{ display: 'flex', justifyContent: 'center', padding: 'var(--spacing-xs) 0 var(--spacing-md)', cursor: 'grab', touchAction: 'none' }}
          >
            <span
              aria-hidden="true"
              style={{ width: 'calc(var(--spacing-xxl) * 2)', height: 'var(--spacing-xs)', borderRadius: 'var(--radius-pill)', background: 'var(--color-surfaceDivider)' }}
            />
          </div>
          {sheetTitle ? (
            <h3 style={{ margin: '0 0 var(--spacing-md)', fontSize: 'var(--text-headline-size)', fontWeight: 'var(--text-headline-weight)' }}>{sheetTitle}</h3>
          ) : null}
          {children}
          {primaryAction ? <div style={{ marginTop: 'var(--spacing-lg)' }}>{primaryAction}</div> : null}
        </div>
      ) : (
        <button
          type="button"
          onClick={() => {
            if (controlledOpen === undefined) setInternalOpen(true);
          }}
          data-testid="preview-sheet-reopen"
          className="lv-interactive lv-hoverable"
          style={{
            marginTop: 'var(--spacing-lg)',
            width: '100%',
            border: 'none',
            background: 'var(--color-brandPrimary)',
            color: 'var(--color-brandOnPrimary)',
            borderRadius: 'var(--radius-button)',
            minHeight: 'var(--touch-min-target)',
            fontWeight: 600,
            cursor: 'pointer',
          }}
        >
          Show settings
        </button>
      )}
    </div>
  );
}
