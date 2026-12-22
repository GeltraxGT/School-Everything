package main

// Static fixture data for the local demo seed. Everything here is
// fictional and test-only. The password for every demo account is
// supplied by Options.Password (default "smoke-test-only", env
// SEED_PASSWORD) and is never stored in this file.

const (
	// SeedTenantSlug is the natural key of the seed tenant. The
	// tenants table has no slug column, so the slug is stored in
	// tenants.short_name.
	SeedTenantSlug      = "smoke-demo"
	SeedTenantLegalName = "Smoke Demo School"
	SeedCampusCode      = "MAIN"
	SeedYearName        = "2026-27"
	// SchoolTimezone is the explicit zone used to decide what
	// "today" means when generating due dates and school days.
	SchoolTimezone = "Asia/Kolkata"
	// DefaultPassword is the test-only demo password.
	DefaultPassword = "smoke-test-only"
)

// userFixture is one demo account. Roles are identity.roles.go preset
// names; an empty Class means tenant scope only.
type userFixture struct {
	Key         string // stable internal key
	Email       string
	DisplayName string
	Roles       []string // preset role names, tenant scope
	ClassRole   string   // optional extra role scoped to ClassCode
	ClassCode   string
}

var userFixtures = []userFixture{
	{Key: "admin", Email: "admin@smoke.test", DisplayName: "Asha Principal",
		Roles: []string{"institution_administrator", "principal", "accountant", "academic_coordinator", "teacher"}},
	{Key: "accountant", Email: "accountant@smoke.test", DisplayName: "Anil Accountant", Roles: []string{"accountant"}},
	{Key: "teacher", Email: "teacher@smoke.test", DisplayName: "Tara Teacher", Roles: []string{"teacher"},
		ClassRole: "class_teacher", ClassCode: "G8-A"},
	{Key: "warden", Email: "warden@smoke.test", DisplayName: "Wasim Warden", Roles: []string{"hostel_warden"}},
	{Key: "parent", Email: "parent@smoke.test", DisplayName: "Priya Sharma", Roles: []string{"parent"}},
	{Key: "preset-admin", Email: "preset-admin@smoke.test", DisplayName: "Preset Admin", Roles: []string{"institution_administrator"}},
	// Two extra staff accounts so the timetable has no
	// teacher double-booking. They are not in the demo table.
	{Key: "staff1", Email: "staff1@smoke.test", DisplayName: "Sunita Staff", Roles: []string{"teacher"}},
	{Key: "staff2", Email: "staff2@smoke.test", DisplayName: "Sanjay Staff", Roles: []string{"teacher"}},
}

type structureFixture struct {
	Kind, Name, Code, ParentCode string
}

var structureFixtures = []structureFixture{
	{Kind: "grade", Name: "Grade 7", Code: "G7"},
	{Kind: "grade", Name: "Grade 8", Code: "G8"},
	{Kind: "section", Name: "Grade 7-A", Code: "G7-A", ParentCode: "G7"},
	{Kind: "section", Name: "Grade 8-A", Code: "G8-A", ParentCode: "G8"},
}

// classCodes are the two classes (sections), in order.
var classCodes = []string{"G7-A", "G8-A"}

var subjectNames = []struct{ Name, Short string }{
	{"Mathematics", "MATH"}, {"English", "ENG"}, {"Science", "SCI"},
	{"Hindi", "HIN"}, {"Social Studies", "SST"}, {"Physical Education", "PE"},
}

type studentFixture struct {
	Admission, First, Last, DOB, Class string
	// ParentKey is "parent" for the two children linked to
	// parent@smoke.test. Other students get a guardian without a login.
	ParentKey string
	Guardian  guardianFixture
}

type guardianFixture struct{ First, Last, Phone, Relation string }

var studentFixtures = []studentFixture{
	{Admission: "SMK-0001", First: "Aarav", Last: "Sharma", DOB: "2014-03-12", Class: "G7-A", ParentKey: "parent",
		Guardian: guardianFixture{"Priya", "Sharma", "9876500001", "mother"}},
	{Admission: "SMK-0002", First: "Ishaan", Last: "Verma", DOB: "2014-06-21", Class: "G7-A",
		Guardian: guardianFixture{"Rohit", "Verma", "9876500002", "father"}},
	{Admission: "SMK-0003", First: "Meera", Last: "Iyer", DOB: "2014-01-30", Class: "G7-A",
		Guardian: guardianFixture{"Lakshmi", "Iyer", "9876500003", "mother"}},
	{Admission: "SMK-0004", First: "Kabir", Last: "Singh", DOB: "2014-09-05", Class: "G7-A",
		Guardian: guardianFixture{"Harpreet", "Singh", "9876500004", "father"}},
	{Admission: "SMK-0005", First: "Zoya", Last: "Khan", DOB: "2014-11-17", Class: "G7-A",
		Guardian: guardianFixture{"Nazia", "Khan", "9876500005", "mother"}},
	{Admission: "SMK-0006", First: "Diya", Last: "Sharma", DOB: "2013-04-08", Class: "G8-A", ParentKey: "parent",
		Guardian: guardianFixture{"Priya", "Sharma", "9876500001", "mother"}},
	{Admission: "SMK-0007", First: "Vihaan", Last: "Patel", DOB: "2013-07-19", Class: "G8-A",
		Guardian: guardianFixture{"Jignesh", "Patel", "9876500007", "father"}},
	{Admission: "SMK-0008", First: "Anaya", Last: "Reddy", DOB: "2013-02-25", Class: "G8-A",
		Guardian: guardianFixture{"Sunitha", "Reddy", "9876500008", "mother"}},
	{Admission: "SMK-0009", First: "Reyansh", Last: "Gupta", DOB: "2013-10-03", Class: "G8-A",
		Guardian: guardianFixture{"Manoj", "Gupta", "9876500009", "father"}},
	{Admission: "SMK-0010", First: "Saanvi", Last: "Nair", DOB: "2013-12-14", Class: "G8-A",
		Guardian: guardianFixture{"Deepa", "Nair", "9876500010", "mother"}},
}

// invoiceFixture: Kind is issued (future due), paid (payment
// recorded) or overdue (past due, unpaid).
type invoiceFixture struct {
	Admission, Description, Kind string
	Amount                       float64
}

var invoiceFixtures = []invoiceFixture{
	// Parent child 1 (7-A): one of each.
	{"SMK-0001", "Tuition Fee Term 1", "paid", 12500},
	{"SMK-0001", "Tuition Fee Term 2", "issued", 12500},
	{"SMK-0001", "Transport Fee Term 1", "overdue", 3200},
	// Parent child 2 (8-A): one of each.
	{"SMK-0006", "Tuition Fee Term 1", "paid", 13500},
	{"SMK-0006", "Tuition Fee Term 2", "issued", 13500},
	{"SMK-0006", "Lab Fee Term 1", "overdue", 1800},
	// Other students.
	{"SMK-0002", "Tuition Fee Term 1", "paid", 12500},
	{"SMK-0003", "Tuition Fee Term 2", "issued", 12500},
	{"SMK-0004", "Tuition Fee Term 1", "overdue", 12500},
	{"SMK-0005", "Tuition Fee Term 2", "issued", 12500},
	{"SMK-0007", "Tuition Fee Term 1", "paid", 13500},
	{"SMK-0008", "Tuition Fee Term 1", "overdue", 13500},
}

// periods: Mon-Fri, 6 periods a day.
var periods = []struct{ Start, End string }{
	{"09:00", "09:45"}, {"09:45", "10:30"}, {"10:45", "11:30"},
	{"11:30", "12:15"}, {"13:00", "13:45"}, {"13:45", "14:30"},
}

// slotStaff[class][period] is the staff user key for each period;
// the subject for period i is subjectNames[i]. teacher@ teaches
// Mathematics in 7-A (P1) and English in 8-A (P2); the two staff
// accounts cover the rest, so no teacher is double-booked.
var slotStaff = map[string][6]string{
	"G7-A": {"teacher", "staff1", "staff1", "staff1", "staff1", "staff1"},
	"G8-A": {"staff2", "teacher", "staff2", "staff2", "staff2", "staff2"},
}

// attendanceSchoolDays is how many past school days (Mon-Fri,
// before today) get a marked and closed session per class.
const attendanceSchoolDays = 10
