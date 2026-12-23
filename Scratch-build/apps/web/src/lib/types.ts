// Domain types, mirroring the OpenAPI contract
// (Scratch-build/api/openapi/openapi.json, v0.5.0-phase5) field for
// field. Money is a plain number in the tenant currency, as the
// contract defines it. Unknown extra fields are ignored at the
// boundary; parsing is lenient so a new optional field cannot break
// the dashboard, but a missing required field surfaces as an error.

export interface User {
  id: string;
  email: string;
  display_name: string;
  status: string;
}

export interface RoleAssignment {
  role: string;
  scope_type: string;
  scope_id: string | null;
  /** Explicit permissions, when the assignment carries them. The
   *  API omits this field for preset roles (see permissions.ts). */
  permissions?: string[];
}

export interface Membership {
  id: string;
  tenant_id: string;
  tenant_name: string;
  user_id: string;
  status: string;
  roles: RoleAssignment[];
}

export interface MeResponse {
  user: User;
  active_tenant_id: string | null;
  memberships: Membership[];
  roles_in_active_tenant: RoleAssignment[];
}

export interface LoginResponse {
  user: User;
  session: { id: string; expires_at: string; device_label?: string | null };
  memberships: Membership[];
  active_tenant_id: string | null;
  csrf_token?: string | null;
}

export interface PaginationMeta {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}

export interface ListResponse<T> {
  data: T[];
  pagination: PaginationMeta;
}

export interface FinanceDashboard {
  as_of: string;
  collection_rate: number;
  currency: string;
  tenant_id: string;
  total_collected: number;
  total_invoiced: number;
  total_outstanding: number;
  total_overdue: number;
  collected_by_method?: { method: string; amount: number }[];
}

export interface AttendanceDay {
  date: string;
  present: number;
  absent: number;
  late: number;
  marked: number;
}

export interface AttendanceClass {
  structure_id: string;
  name: string;
  present: number;
  absent: number;
  late: number;
  marked: number;
}

export interface AttendanceDashboard {
  as_of: string;
  attendance_rate: number;
  present: number;
  absent: number;
  late: number;
  sessions: number;
  escalated_absences: number;
  daily?: AttendanceDay[];
  by_class?: AttendanceClass[];
  most_absent?: { student_id: string; present: number; absent: number; marked: number }[];
  tenant_id: string;
}

export interface HostelDashboard {
  as_of: string;
  occupancy_rate: number;
  occupied_beds: number;
  total_beds: number;
  active_outpasses: number;
  open_tickets: number;
  pending_applications: number;
  tenant_id: string;
}

export interface AcademicDashboard {
  as_of: string;
  assessments: number;
  published_results: number;
  absent_marks: number;
  average_score: number;
  pass_rate: number;
  tenant_id: string;
}

export interface InvoiceLine {
  fee_head_id?: string;
  description?: string;
  amount: number;
}

export interface Invoice {
  id: string;
  invoice_number: string;
  student_id: string;
  fee_plan_id: string;
  status: 'draft' | 'issued' | 'partially_paid' | 'paid' | 'overdue' | 'void' | string;
  currency: string;
  total_amount: number;
  paid_amount: number;
  outstanding_amount: number;
  due_date: string;
  issued_at: string;
  lines: InvoiceLine[];
}

export interface Student {
  id: string;
  first_name: string;
  last_name: string;
  admission_number: string;
  roll_number: string;
  enrollment_status: string;
  structure_id: string;
  academic_year_id: string;
  date_of_birth: string;
  user_id: string;
}

export interface FeeHead {
  id: string;
  code: string;
  name: string;
  category: string;
  description: string;
  is_active: boolean;
}

export interface AcademicYear {
  id: string;
  name: string;
  starts_on: string;
  ends_on: string;
  status: string;
}

export interface AcademicStructure {
  id: string;
  name: string;
  kind: string;
  code: string | null;
  academic_year_id: string | null;
}

export interface FeePlan {
  id: string;
  name: string;
  fee_head_id: string;
  academic_year_id: string;
  amount: number;
  currency: string;
  instalment_count: number;
  is_active: boolean;
}

export interface Payment {
  id: string;
  invoice_id: string;
  student_id: string;
  amount: number;
  currency: string;
  method: string;
  status: string;
  paid_at: string;
  gateway_reference: string;
  receipt_id: string;
}

export interface Concession {
  id: string;
  student_id: string;
  fee_head_id: string;
  type: string;
  value: number;
  value_type: string;
  reason: string;
  status: string;
}

export interface Waiver {
  id: string;
  invoice_id: string;
  student_id: string;
  amount: number;
  currency: string;
  reason: string;
  status: string;
}

export interface Guardian {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  user_id: string;
  emergency_priority: number;
}

export interface Refund {
  id: string;
  invoice_id: string;
  payment_id: string;
  student_id: string;
  amount: number;
  currency: string;
  reason: string;
  status: string;
}

export interface NotificationItem {
  id: string;
  title: string;
  body: string;
  category: string;
  is_read: boolean;
  created_at: string;
  deep_link: string | null;
  related_resource_type: string | null;
  related_resource_id: string | null;
}

export interface AuditEvent {
  id: string;
  action: string;
  actor_id: string;
  actor_type: string;
  domain: string;
  resource_type: string;
  resource_id: string;
  workflow: string;
  occurred_at: string;
}

export interface TimetableSlot {
  id: string;
  structure_id: string;
  subject_id: string;
  staff_user_id: string;
  day_of_week: number;
  starts_at: string;
  ends_at: string;
  room: string;
  status: string;
}

export interface Conversation {
  id: string;
  type: string;
  title: string | null;
  member_count: number;
  unread_count: number;
  last_message_preview: string | null;
  last_message_at: string | null;
}

export interface HostelSummary {
  building_id: string;
  name: string;
  building_type: string;
  status: string;
  total_beds: number;
  occupied_beds: number;
  out_now: number;
  pending_out_passes: number;
  pending_applications: number;
  open_tickets: number;
}

export interface HostelTicket { id: string; student_id: string; building_id: string; title: string; priority: string; status: string; created_at: string }

export interface StaffMember { id: string; email: string; display_name: string; roles: RoleAssignment[]; status: string; created_at: string }

export interface Invitation { id: string; email: string; display_name?: string; roles: RoleAssignment[]; status: string; created_at: string; expires_at: string }

export interface HostelOutPass {
  id: string;
  allocation_id: string;
  student_id: string;
  reason: string;
  leave_at: string;
  expected_return_at: string;
  status: string;
  created_at: string;
}

export type RollStatus = 'present' | 'absent' | 'on_leave';

export interface HostelBedPlace {
  bed_id: string;
  bed_number: string;
  status: string;
  room_id: string;
  room_number: string;
  room_type: string;
  floor_number: number;
  block_name: string;
  building_id: string;
  allocation_id: string | null;
  student_id: string | null;
  student_name: string | null;
  class_name: string | null;
  since: string | null;
}

export interface HostelBedRequest {
  student_id: string;
  student_name: string;
  class_name: string | null;
  academic_year_id: string;
  building_id: string | null;
  preferred_room_type: string | null;
  accepted_at: string;
}

export interface HostelBedMap { beds: HostelBedPlace[]; waiting: HostelBedRequest[] }

export interface HostelFamily {
  children: { student_id: string; name: string; academic_year_id: string; application_id: string | null; application_status: string | null; hostel_name: string | null; room_number: string | null; bed_number: string | null }[];
  hostels: { building_id: string; name: string; building_type: string; free_beds: number }[];
}

export interface HostelRollCall {
  id: string;
  building_id: string;
  roll_call_date: string;
  session: string;
  present_count: number;
  absent_count: number;
  records: { student_id: string; status: RollStatus }[];
  created_at: string;
}

export interface HostelVisitor {
  id: string;
  student_id: string;
  relation?: string | null;
  visit_date: string;
  status: string;
  name?: string;
  visitor_name?: string;
  purpose: string;
  checked_in_at: string | null;
  checked_out_at: string | null;
}

export interface AttendanceSummary {
  student_id: string;
  attendance_percentage: number;
  present: number;
  absent: number;
  late: number;
  excused: number;
  total_sessions: number;
}

export function studentName(s: Pick<Student, 'first_name' | 'last_name'>): string {
  return `${s.first_name} ${s.last_name}`.trim();
}
