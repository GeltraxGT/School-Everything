// Tickets, inventory assets, and stock checks. Asset issue and
// return move the asset status between available and issued; the
// contract carries no per-unit count on issue or return, so the
// quantity column is untouched by those transitions.
package hostel

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// ---- tickets ----

const ticketColumns = `id::text, tenant_id::text, student_id::text,
	building_id::text, room_id::text, category, title, description,
	priority, status, assigned_to_user_id::text, created_at, updated_at`

func scanTicket(row pgx.Row) (HostelTicket, error) {
	var t HostelTicket
	err := row.Scan(&t.ID, &t.TenantID, &t.StudentID, &t.BuildingID,
		&t.RoomID, &t.Category, &t.Title, &t.Description, &t.Priority,
		&t.Status, &t.AssignedToUserID, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func validTicketCategory(c string) bool {
	switch c {
	case "maintenance", "plumbing", "electrical", "housekeeping", "internet", "other":
		return true
	}
	return false
}

func validTicketPriority(p string) bool {
	switch p {
	case "low", "medium", "high", "urgent":
		return true
	}
	return false
}

// CreateTicket opens a maintenance or complaint ticket. The
// contract gates creation on hostel.ticket.manage.
func (s *Service) CreateTicket(ctx context.Context, auth *identity.AuthContext, req HostelTicketCreateRequest) (*HostelTicket, error) {
	tenant, err := requirePermission(auth, permTicketManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if err := inScope(ctx, s.db.Pool(), auth, tenant, "hostel_buildings", byOwnID, req.BuildingID, "Building"); err != nil {
		return nil, err
	}
	if req.RoomID != "" && !validUUID(req.RoomID) {
		return nil, errValidation("room_id is not a valid UUID")
	}
	if !validTicketCategory(req.Category) {
		return nil, errValidation("category is invalid")
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, errValidation("title is required")
	}
	if strings.TrimSpace(req.Description) == "" {
		return nil, errValidation("description is required")
	}
	priority := "medium"
	if req.Priority != "" {
		if !validTicketPriority(req.Priority) {
			return nil, errValidation("priority is invalid")
		}
		priority = req.Priority
	}
	var created HostelTicket
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		ok, err = buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		var room any
		if req.RoomID != "" {
			ok, err := existsRow(ctx, tx,
				`SELECT count(*) FROM hostel_rooms WHERE tenant_id = $1 AND id = $2`, tenant, req.RoomID)
			if err != nil {
				return fmt.Errorf("hostel: check room: %w", err)
			}
			if !ok {
				return errNotFound("Room")
			}
			room = req.RoomID
		}
		row, err := scanTicket(tx.QueryRow(ctx,
			`INSERT INTO hostel_tickets
				(tenant_id, student_id, building_id, room_id, category, title, description, priority)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 RETURNING `+ticketColumns,
			tenant, req.StudentID, req.BuildingID, room, req.Category,
			strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), priority))
		if err != nil {
			return fmt.Errorf("hostel: create ticket: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListTickets lists tickets of the session tenant.
func (s *Service) ListTickets(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelTicketListResponse, error) {
	tenant, err := requirePermission(auth, permTicketRead)
	if err != nil {
		return HostelTicketListResponse{}, err
	}
	switch statusFilter {
	case "", ticketOpen, ticketTriaged, ticketInProgress, ticketResolved, ticketClosed, ticketEscalated:
	default:
		return HostelTicketListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byBuildingID)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_tickets `+where, args...).Scan(&total); err != nil {
		return HostelTicketListResponse{}, fmt.Errorf("hostel: count tickets: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+ticketColumns+`
		 FROM hostel_tickets `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelTicketListResponse{}, fmt.Errorf("hostel: list tickets: %w", err)
	}
	defer rows.Close()
	out := HostelTicketListResponse{Data: []HostelTicket{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return HostelTicketListResponse{}, fmt.Errorf("hostel: scan ticket: %w", err)
		}
		out.Data = append(out.Data, t)
	}
	return out, rows.Err()
}

// GetTicket reads one ticket of the session tenant.
func (s *Service) GetTicket(ctx context.Context, auth *identity.AuthContext, id string) (*HostelTicket, error) {
	tenant, err := requirePermission(auth, permTicketRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("ticket id is not a valid UUID")
	}
	t, err := scanTicket(s.db.Pool().QueryRow(ctx,
		`SELECT `+ticketColumns+`
		 FROM hostel_tickets WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Ticket")
		}
		return nil, fmt.Errorf("hostel: find ticket: %w", err)
	}
	return &t, nil
}

// UpdateTicket updates a ticket. Only allowlisted fields change.
func (s *Service) UpdateTicket(ctx context.Context, auth *identity.AuthContext, id string, req HostelTicketUpdateRequest) (*HostelTicket, error) {
	tenant, err := requirePermission(auth, permTicketManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("ticket id is not a valid UUID")
	}
	if req.Priority != nil && !validTicketPriority(*req.Priority) {
		return nil, errValidation("priority is invalid")
	}
	if req.Status != nil {
		switch *req.Status {
		case ticketOpen, ticketTriaged, ticketInProgress, ticketResolved, ticketClosed, ticketEscalated:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	if req.AssignedToUserID != nil && *req.AssignedToUserID != "" && !validUUID(*req.AssignedToUserID) {
		return nil, errValidation("assigned_to_user_id is not a valid UUID")
	}
	var updated HostelTicket
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		t, err := scanTicket(tx.QueryRow(ctx,
			`SELECT `+ticketColumns+`
			 FROM hostel_tickets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Ticket")
			}
			return fmt.Errorf("hostel: find ticket: %w", err)
		}
		assignee := t.AssignedToUserID
		if req.AssignedToUserID != nil {
			if strings.TrimSpace(*req.AssignedToUserID) == "" {
				assignee = nil
			} else {
				ok, err := userExists(ctx, tx, *req.AssignedToUserID)
				if err != nil {
					return fmt.Errorf("hostel: check assignee: %w", err)
				}
				if !ok {
					return errNotFound("User")
				}
				assignee = req.AssignedToUserID
			}
		}
		priority := t.Priority
		if req.Priority != nil {
			priority = *req.Priority
		}
		status := t.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanTicket(tx.QueryRow(ctx,
			`UPDATE hostel_tickets
			 SET assigned_to_user_id = $3, priority = $4, status = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+ticketColumns,
			tenant, id, assignee, priority, status))
		if err != nil {
			return fmt.Errorf("hostel: update ticket: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// TriageTicket triages a ticket: it sets its priority and
// assignee. An open ticket moves to triaged; a ticket already
// past triage keeps its status.
func (s *Service) TriageTicket(ctx context.Context, auth *identity.AuthContext, id string, req HostelTicketTriageRequest) (*HostelTicket, error) {
	tenant, err := requirePermission(auth, permTicketManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("ticket id is not a valid UUID")
	}
	if req.Priority != "" && !validTicketPriority(req.Priority) {
		return nil, errValidation("priority is invalid")
	}
	if req.AssignedToUserID != "" && !validUUID(req.AssignedToUserID) {
		return nil, errValidation("assigned_to_user_id is not a valid UUID")
	}
	var updated HostelTicket
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		t, err := scanTicket(tx.QueryRow(ctx,
			`SELECT `+ticketColumns+`
			 FROM hostel_tickets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Ticket")
			}
			return fmt.Errorf("hostel: find ticket: %w", err)
		}
		switch t.Status {
		case ticketResolved, ticketClosed:
			return errConflict("hostel.ticket_not_triagable", "A resolved or closed ticket cannot be triaged.")
		}
		assignee := t.AssignedToUserID
		if req.AssignedToUserID != "" {
			ok, err := userExists(ctx, tx, req.AssignedToUserID)
			if err != nil {
				return fmt.Errorf("hostel: check assignee: %w", err)
			}
			if !ok {
				return errNotFound("User")
			}
			assignee = &req.AssignedToUserID
		}
		priority := t.Priority
		if req.Priority != "" {
			priority = req.Priority
		}
		status := t.Status
		if status == ticketOpen {
			status = ticketTriaged
		}
		row, err := scanTicket(tx.QueryRow(ctx,
			`UPDATE hostel_tickets
			 SET assigned_to_user_id = $3, priority = $4, status = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+ticketColumns,
			tenant, id, assignee, priority, status))
		if err != nil {
			return fmt.Errorf("hostel: triage ticket: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ResolveTicket resolves a ticket and emits hostel.ticket.resolved.
func (s *Service) ResolveTicket(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*HostelTicket, error) {
	tenant, err := requirePermission(auth, permTicketManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("ticket id is not a valid UUID")
	}
	var updated HostelTicket
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		t, err := scanTicket(tx.QueryRow(ctx,
			`SELECT `+ticketColumns+`
			 FROM hostel_tickets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Ticket")
			}
			return fmt.Errorf("hostel: find ticket: %w", err)
		}
		switch t.Status {
		case ticketResolved, ticketClosed:
			return errConflict("hostel.ticket_not_resolvable", "A resolved or closed ticket cannot be resolved again.")
		}
		row, err := scanTicket(tx.QueryRow(ctx,
			`UPDATE hostel_tickets
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+ticketColumns,
			tenant, id, ticketResolved))
		if err != nil {
			return fmt.Errorf("hostel: resolve ticket: %w", err)
		}
		updated = row
		return appendEvent(ctx, s.outbox, tx, eventTicketResolved, tenant, correlationID, map[string]any{
			"ticket_id":   updated.ID,
			"building_id": updated.BuildingID,
			"student_id":  updated.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- inventory assets ----

const assetColumns = `id::text, tenant_id::text, building_id::text,
	name, category, quantity, condition, location, status,
	created_at, updated_at`

func scanAsset(row pgx.Row) (HostelAsset, error) {
	var a HostelAsset
	err := row.Scan(&a.ID, &a.TenantID, &a.BuildingID, &a.Name,
		&a.Category, &a.Quantity, &a.Condition, &a.Location, &a.Status,
		&a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func validAssetCategory(c string) bool {
	switch c {
	case "furniture", "appliance", "linen", "kitchen", "sports", "other":
		return true
	}
	return false
}

// CreateAsset creates a hostel inventory asset.
func (s *Service) CreateAsset(ctx context.Context, auth *identity.AuthContext, req HostelAssetCreateRequest) (*HostelAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if !validAssetCategory(req.Category) {
		return nil, errValidation("category is invalid")
	}
	if req.Quantity < 0 {
		return nil, errValidation("quantity must not be negative")
	}
	var created HostelAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		row, err := scanAsset(tx.QueryRow(ctx,
			`INSERT INTO hostel_assets
				(tenant_id, building_id, name, category, quantity)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+assetColumns,
			tenant, req.BuildingID, strings.TrimSpace(req.Name), req.Category, req.Quantity))
		if err != nil {
			return fmt.Errorf("hostel: create asset: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListAssets lists inventory assets of the session tenant.
func (s *Service) ListAssets(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelAssetListResponse, error) {
	tenant, err := requirePermission(auth, permInventoryRead)
	if err != nil {
		return HostelAssetListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_assets WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelAssetListResponse{}, fmt.Errorf("hostel: count assets: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+assetColumns+`
		 FROM hostel_assets WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelAssetListResponse{}, fmt.Errorf("hostel: list assets: %w", err)
	}
	defer rows.Close()
	out := HostelAssetListResponse{Data: []HostelAsset{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return HostelAssetListResponse{}, fmt.Errorf("hostel: scan asset: %w", err)
		}
		out.Data = append(out.Data, a)
	}
	return out, rows.Err()
}

// GetAsset reads one inventory asset of the session tenant.
func (s *Service) GetAsset(ctx context.Context, auth *identity.AuthContext, id string) (*HostelAsset, error) {
	tenant, err := requirePermission(auth, permInventoryRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("asset id is not a valid UUID")
	}
	a, err := scanAsset(s.db.Pool().QueryRow(ctx,
		`SELECT `+assetColumns+`
		 FROM hostel_assets WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Asset")
		}
		return nil, fmt.Errorf("hostel: find asset: %w", err)
	}
	return &a, nil
}

// UpdateAsset updates an inventory asset. Only allowlisted fields change.
func (s *Service) UpdateAsset(ctx context.Context, auth *identity.AuthContext, id string, req HostelAssetUpdateRequest) (*HostelAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("asset id is not a valid UUID")
	}
	if req.Condition != nil {
		switch *req.Condition {
		case "good", "fair", "poor", "damaged":
		default:
			return nil, errValidation("condition is invalid")
		}
	}
	if req.Quantity != nil && *req.Quantity < 0 {
		return nil, errValidation("quantity must not be negative")
	}
	if req.Status != nil {
		switch *req.Status {
		case assetAvailable, assetIssued, assetMaintenance, assetRetired:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAsset(tx.QueryRow(ctx,
			`SELECT `+assetColumns+`
			 FROM hostel_assets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Asset")
			}
			return fmt.Errorf("hostel: find asset: %w", err)
		}
		condition := a.Condition
		if req.Condition != nil {
			condition = *req.Condition
		}
		location := a.Location
		if req.Location != nil {
			if strings.TrimSpace(*req.Location) == "" {
				location = nil
			} else {
				l := strings.TrimSpace(*req.Location)
				location = &l
			}
		}
		quantity := a.Quantity
		if req.Quantity != nil {
			quantity = *req.Quantity
		}
		status := a.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanAsset(tx.QueryRow(ctx,
			`UPDATE hostel_assets
			 SET condition = $3, location = $4, quantity = $5, status = $6, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+assetColumns,
			tenant, id, condition, location, quantity, status))
		if err != nil {
			return fmt.Errorf("hostel: update asset: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// IssueAsset issues an asset to a resident. Only an available
// asset with stock on hand can be issued.
func (s *Service) IssueAsset(ctx context.Context, auth *identity.AuthContext, id string) (*HostelAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("asset id is not a valid UUID")
	}
	var updated HostelAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAsset(tx.QueryRow(ctx,
			`SELECT `+assetColumns+`
			 FROM hostel_assets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Asset")
			}
			return fmt.Errorf("hostel: find asset: %w", err)
		}
		if a.Status != assetAvailable {
			return errConflict("hostel.asset_not_issuable", "Only an available asset can be issued.")
		}
		if a.Quantity < 1 {
			return errConflict("hostel.asset_out_of_stock", "The asset has no stock on hand to issue.")
		}
		row, err := scanAsset(tx.QueryRow(ctx,
			`UPDATE hostel_assets
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+assetColumns,
			tenant, id, assetIssued))
		if err != nil {
			return fmt.Errorf("hostel: issue asset: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ReturnAsset records the return of an issued asset.
func (s *Service) ReturnAsset(ctx context.Context, auth *identity.AuthContext, id string) (*HostelAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("asset id is not a valid UUID")
	}
	var updated HostelAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAsset(tx.QueryRow(ctx,
			`SELECT `+assetColumns+`
			 FROM hostel_assets WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Asset")
			}
			return fmt.Errorf("hostel: find asset: %w", err)
		}
		if a.Status != assetIssued {
			return errConflict("hostel.asset_not_returnable", "Only an issued asset can be returned.")
		}
		row, err := scanAsset(tx.QueryRow(ctx,
			`UPDATE hostel_assets
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+assetColumns,
			tenant, id, assetAvailable))
		if err != nil {
			return fmt.Errorf("hostel: return asset: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- stock checks ----

const stockCheckColumns = `id::text, tenant_id::text, building_id::text,
	checked_by_user_id::text, check_date::text, discrepancy_count,
	notes, created_at, updated_at`

func scanStockCheck(row pgx.Row) (HostelStockCheck, error) {
	var c HostelStockCheck
	err := row.Scan(&c.ID, &c.TenantID, &c.BuildingID, &c.CheckedByUserID,
		&c.CheckDate, &c.DiscrepancyCount, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// CreateStockCheck records an inventory stock check for a building.
// The discrepancy count starts at zero: the create request carries
// no count, and a later audit adjusts it.
func (s *Service) CreateStockCheck(ctx context.Context, auth *identity.AuthContext, req HostelStockCheckCreateRequest) (*HostelStockCheck, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if !validDate(req.CheckDate) {
		return nil, errValidation("check_date must be a YYYY-MM-DD date")
	}
	var created HostelStockCheck
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		var notes any
		if strings.TrimSpace(req.Notes) != "" {
			notes = strings.TrimSpace(req.Notes)
		}
		row, err := scanStockCheck(tx.QueryRow(ctx,
			`INSERT INTO hostel_stock_checks
				(tenant_id, building_id, checked_by_user_id, check_date, notes)
			 VALUES ($1, $2, $3, $4::date, $5)
			 RETURNING `+stockCheckColumns,
			tenant, req.BuildingID, auth.User.ID, req.CheckDate, notes))
		if err != nil {
			return fmt.Errorf("hostel: create stock check: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListStockChecks lists stock checks of the session tenant.
func (s *Service) ListStockChecks(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelStockCheckListResponse, error) {
	tenant, err := requirePermission(auth, permInventoryRead)
	if err != nil {
		return HostelStockCheckListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_stock_checks WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelStockCheckListResponse{}, fmt.Errorf("hostel: count stock checks: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+stockCheckColumns+`
		 FROM hostel_stock_checks WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY check_date DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelStockCheckListResponse{}, fmt.Errorf("hostel: list stock checks: %w", err)
	}
	defer rows.Close()
	out := HostelStockCheckListResponse{Data: []HostelStockCheck{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		c, err := scanStockCheck(rows)
		if err != nil {
			return HostelStockCheckListResponse{}, fmt.Errorf("hostel: scan stock check: %w", err)
		}
		out.Data = append(out.Data, c)
	}
	return out, rows.Err()
}
