// Mess menus and meal attendance. Mess billing is a stub linkage
// only: no finance reference is recorded anywhere here, and no
// finance code is built. Meal attendance marks against a menu;
// the meal on the mark must match the menu's meal.
package hostel

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// ---- mess menus ----

const messMenuColumns = `id::text, tenant_id::text, building_id::text,
	menu_date::text, meal, items, published, created_at, updated_at`

func scanMessMenu(row pgx.Row) (HostelMessMenu, error) {
	var m HostelMessMenu
	err := row.Scan(&m.ID, &m.TenantID, &m.BuildingID, &m.MenuDate,
		&m.Meal, &m.Items, &m.Published, &m.CreatedAt, &m.UpdatedAt)
	if m.Items == nil {
		m.Items = []string{}
	}
	return m, err
}

func validMeal(meal string) bool {
	switch meal {
	case "breakfast", "lunch", "snacks", "dinner":
		return true
	}
	return false
}

// CreateMessMenu creates a mess menu. One menu per building,
// date, and meal.
func (s *Service) CreateMessMenu(ctx context.Context, auth *identity.AuthContext, req HostelMessMenuCreateRequest) (*HostelMessMenu, error) {
	tenant, err := requirePermission(auth, permMessManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if !validDate(req.MenuDate) {
		return nil, errValidation("menu_date must be a YYYY-MM-DD date")
	}
	if !validMeal(req.Meal) {
		return nil, errValidation("meal is invalid")
	}
	items := req.Items
	if items == nil {
		items = []string{}
	}
	for _, item := range items {
		if strings.TrimSpace(item) == "" {
			return nil, errValidation("menu items must not be empty")
		}
	}
	var created HostelMessMenu
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		row, err := scanMessMenu(tx.QueryRow(ctx,
			`INSERT INTO hostel_mess_menus
				(tenant_id, building_id, menu_date, meal, items)
			 VALUES ($1, $2, $3::date, $4, $5)
			 RETURNING `+messMenuColumns,
			tenant, req.BuildingID, req.MenuDate, req.Meal, items))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("hostel.mess_menu_exists", "A mess menu already exists for this building, date, and meal.")
			}
			return fmt.Errorf("hostel: create mess menu: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListMessMenus lists mess menus of the session tenant.
func (s *Service) ListMessMenus(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelMessMenuListResponse, error) {
	tenant, err := requirePermission(auth, permMessRead)
	if err != nil {
		return HostelMessMenuListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_mess_menus WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelMessMenuListResponse{}, fmt.Errorf("hostel: count mess menus: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+messMenuColumns+`
		 FROM hostel_mess_menus WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY menu_date DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelMessMenuListResponse{}, fmt.Errorf("hostel: list mess menus: %w", err)
	}
	defer rows.Close()
	out := HostelMessMenuListResponse{Data: []HostelMessMenu{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		m, err := scanMessMenu(rows)
		if err != nil {
			return HostelMessMenuListResponse{}, fmt.Errorf("hostel: scan mess menu: %w", err)
		}
		out.Data = append(out.Data, m)
	}
	return out, rows.Err()
}

// GetMessMenu reads one mess menu of the session tenant.
func (s *Service) GetMessMenu(ctx context.Context, auth *identity.AuthContext, id string) (*HostelMessMenu, error) {
	tenant, err := requirePermission(auth, permMessRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("mess menu id is not a valid UUID")
	}
	m, err := scanMessMenu(s.db.Pool().QueryRow(ctx,
		`SELECT `+messMenuColumns+`
		 FROM hostel_mess_menus WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Mess menu")
		}
		return nil, fmt.Errorf("hostel: find mess menu: %w", err)
	}
	return &m, nil
}

// ---- meal attendance ----

const mealAttendanceColumns = `id::text, tenant_id::text, menu_id::text,
	student_id::text, meal, attended, created_at, updated_at`

func scanMealAttendance(row pgx.Row) (HostelMealAttendance, error) {
	var m HostelMealAttendance
	err := row.Scan(&m.ID, &m.TenantID, &m.MenuID, &m.StudentID,
		&m.Meal, &m.Attended, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

// CreateMealAttendance marks meal attendance against a menu. One
// mark per menu and student; the meal must match the menu's meal.
func (s *Service) CreateMealAttendance(ctx context.Context, auth *identity.AuthContext, req HostelMealAttendanceCreateRequest) (*HostelMealAttendance, error) {
	tenant, err := requirePermission(auth, permMessManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.MenuID) {
		return nil, errValidation("menu_id is not a valid UUID")
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if !validMeal(req.Meal) {
		return nil, errValidation("meal is invalid")
	}
	var created HostelMealAttendance
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var menuMeal string
		err := tx.QueryRow(ctx,
			`SELECT meal FROM hostel_mess_menus WHERE tenant_id = $1 AND id = $2`,
			tenant, req.MenuID).Scan(&menuMeal)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Mess menu")
			}
			return fmt.Errorf("hostel: find mess menu: %w", err)
		}
		if menuMeal != req.Meal {
			return errValidation("meal does not match the menu's meal")
		}
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		row, err := scanMealAttendance(tx.QueryRow(ctx,
			`INSERT INTO hostel_meal_attendance
				(tenant_id, menu_id, student_id, meal, attended)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+mealAttendanceColumns,
			tenant, req.MenuID, req.StudentID, req.Meal, req.Attended))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("hostel.meal_attendance_exists", "Meal attendance is already marked for this student and menu.")
			}
			return fmt.Errorf("hostel: create meal attendance: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListMealAttendance lists meal attendance marks of the session tenant.
func (s *Service) ListMealAttendance(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelMealAttendanceListResponse, error) {
	tenant, err := requirePermission(auth, permMessRead)
	if err != nil {
		return HostelMealAttendanceListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_meal_attendance WHERE tenant_id = $1`+scopeSQL(auth, byMenu), tenant).Scan(&total); err != nil {
		return HostelMealAttendanceListResponse{}, fmt.Errorf("hostel: count meal attendance: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+mealAttendanceColumns+`
		 FROM hostel_meal_attendance WHERE tenant_id = $1`+scopeSQL(auth, byMenu)+`
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelMealAttendanceListResponse{}, fmt.Errorf("hostel: list meal attendance: %w", err)
	}
	defer rows.Close()
	out := HostelMealAttendanceListResponse{Data: []HostelMealAttendance{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		m, err := scanMealAttendance(rows)
		if err != nil {
			return HostelMealAttendanceListResponse{}, fmt.Errorf("hostel: scan meal attendance: %w", err)
		}
		out.Data = append(out.Data, m)
	}
	return out, rows.Err()
}
