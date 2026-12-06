-- 0013: library-owned tables: catalogue items, copies,
-- loans, reservations, and fines.
-- Owner: internal/domains/library. No other module writes to
-- these tables; other modules read library data through the
-- library interface, never by direct SQL.
--
-- Contract: api/openapi/openapi.json v0.4.0-phase4, Library*
-- schemas. Every contract field is a column; required contract
-- fields are NOT NULL. Status columns carry the initial state
-- as DEFAULT because create requests never supply a status.
--
-- Fines are a finance stub reference only (contract): the
-- finance_invoice_id column stays NULL until a finance invoice
-- exists in Phase 5. It carries NO foreign key because no
-- finance table exists yet; no finance table is created here.
--
-- Tenant-consistent foreign keys, same shape as 0012: every FK
-- that names a parent with a tenant_id is composite on
-- (tenant_id, parent_id) against the parent's UNIQUE
-- (tenant_id, id). User references stay single-column FKs to
-- users (id): users are global and carry no tenant_id.
--
-- One active loan per copy IS enforced: the partial unique
-- index below. A returned loan frees the copy for a new loan;
-- an overdue or renewed loan still holds it. One active
-- reservation per student per catalogue item IS enforced the
-- same way: a student holds one queue position per item.
CREATE TABLE IF NOT EXISTS library_catalogue_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    title text NOT NULL,
    author text,
    isbn text,
    publisher text,
    language text,
    published_year integer,
    category text NOT NULL
        CHECK (category IN ('textbook', 'reference', 'fiction', 'non_fiction', 'journal', 'magazine', 'digital', 'other')),
    total_copies integer NOT NULL CHECK (total_copies >= 0),
    available_copies integer NOT NULL CHECK (available_copies >= 0),
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'archived')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (char_length(title) <= 256),
    CHECK (author IS NULL OR char_length(author) <= 128),
    CHECK (isbn IS NULL OR char_length(isbn) <= 32),
    CHECK (publisher IS NULL OR char_length(publisher) <= 128),
    CHECK (language IS NULL OR char_length(language) <= 64),
    CHECK (available_copies <= total_copies)
);

CREATE INDEX IF NOT EXISTS idx_library_catalogue_tenant_category
    ON library_catalogue_items (tenant_id, category);
CREATE INDEX IF NOT EXISTS idx_library_catalogue_tenant_status
    ON library_catalogue_items (tenant_id, status);

CREATE TABLE IF NOT EXISTS library_copies (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    catalogue_item_id uuid NOT NULL,
    barcode text NOT NULL,
    condition text NOT NULL DEFAULT 'good'
        CHECK (condition IN ('new', 'good', 'fair', 'poor', 'damaged')),
    location text,
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'on_loan', 'reserved', 'maintenance', 'lost')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, barcode),
    FOREIGN KEY (tenant_id, catalogue_item_id)
        REFERENCES library_catalogue_items (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(barcode) <= 64),
    CHECK (location IS NULL OR char_length(location) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_library_copies_tenant_item
    ON library_copies (tenant_id, catalogue_item_id);
CREATE INDEX IF NOT EXISTS idx_library_copies_tenant_status
    ON library_copies (tenant_id, status);

CREATE TABLE IF NOT EXISTS library_loans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    copy_id uuid NOT NULL,
    student_id uuid NOT NULL,
    issued_at timestamptz NOT NULL,
    due_at timestamptz NOT NULL,
    returned_at timestamptz,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'returned', 'overdue', 'renewed')),
    renewed_count integer NOT NULL DEFAULT 0 CHECK (renewed_count >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, copy_id) REFERENCES library_copies (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (due_at >= issued_at),
    CHECK (returned_at IS NULL OR returned_at >= issued_at)
);

-- One active loan per copy: a second loan for the same copy
-- is rejected while the first is active, overdue, or renewed;
-- a returned loan frees the copy for a new loan.
CREATE UNIQUE INDEX IF NOT EXISTS idx_library_loans_one_active_copy
    ON library_loans (tenant_id, copy_id)
    WHERE status IN ('active', 'overdue', 'renewed');
CREATE INDEX IF NOT EXISTS idx_library_loans_tenant_student
    ON library_loans (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_library_loans_tenant_due
    ON library_loans (tenant_id, due_at) WHERE status IN ('active', 'overdue', 'renewed');

CREATE TABLE IF NOT EXISTS library_reservations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    catalogue_item_id uuid NOT NULL,
    student_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'fulfilled', 'cancelled', 'expired')),
    queue_position integer NOT NULL CHECK (queue_position >= 1),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, catalogue_item_id)
        REFERENCES library_catalogue_items (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id)
);

-- One active reservation per student per catalogue item: a
-- student holds one queue position per item.
CREATE UNIQUE INDEX IF NOT EXISTS idx_library_reservations_one_active
    ON library_reservations (tenant_id, catalogue_item_id, student_id)
    WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_library_reservations_tenant_item
    ON library_reservations (tenant_id, catalogue_item_id, queue_position);
CREATE INDEX IF NOT EXISTS idx_library_reservations_tenant_student
    ON library_reservations (tenant_id, student_id);

CREATE TABLE IF NOT EXISTS library_fines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    loan_id uuid,
    amount numeric(12, 2) NOT NULL CHECK (amount >= 0),
    currency text NOT NULL,
    reason text NOT NULL
        CHECK (reason IN ('overdue', 'damaged', 'lost')),
    status text NOT NULL DEFAULT 'unpaid'
        CHECK (status IN ('unpaid', 'paid', 'waived')),
    finance_category text NOT NULL DEFAULT 'library_fines',
    finance_invoice_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, loan_id)
        REFERENCES library_loans (tenant_id, id) ON DELETE SET NULL,
    CHECK (char_length(currency) = 3),
    CHECK (char_length(finance_category) <= 64)
);

CREATE INDEX IF NOT EXISTS idx_library_fines_tenant_student
    ON library_fines (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_library_fines_tenant_status
    ON library_fines (tenant_id, status);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE library_catalogue_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE library_copies ENABLE ROW LEVEL SECURITY;
ALTER TABLE library_loans ENABLE ROW LEVEL SECURITY;
ALTER TABLE library_reservations ENABLE ROW LEVEL SECURITY;
ALTER TABLE library_fines ENABLE ROW LEVEL SECURITY;

CREATE POLICY library_catalogue_items_tenant_isolation ON library_catalogue_items
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY library_copies_tenant_isolation ON library_copies
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY library_loans_tenant_isolation ON library_loans
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY library_reservations_tenant_isolation ON library_reservations
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY library_fines_tenant_isolation ON library_fines
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
