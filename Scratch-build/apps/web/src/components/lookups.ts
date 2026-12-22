import { useQueries } from '@tanstack/react-query';
import { api } from '../lib/api';
import { studentName, type Invoice, type ListResponse, type Student } from '../lib/types';
import { useApiQuery } from './ui';

// Rows carry ids; people read names. Names come from the API that
// owns them, cached, so no screen shows a raw id when a name exists.
// While one loads the cell shows "…"; if it fails, a short id.

export function useStudentNames(studentIds: string[]): (id: string) => string {
  // One list request covers most schools; only ids past the first 100
  // are asked for one by one, so a table does not send 20 requests.
  const list = useApiQuery<ListResponse<Student>>(['students', 'names'], '/api/v1/students', { page_size: '100' }, studentIds.length > 0);
  const listed = new Map((list.data?.data ?? []).map((s) => [s.id, s]));
  const unique = list.isPending ? [] : Array.from(new Set(studentIds)).filter((id) => !listed.has(id));
  const results = useQueries({
    queries: unique.map((id) => ({
      queryKey: ['finance-student-name', id],
      queryFn: async () => (await api.get<Student>(`/api/v1/students/${id}`)).data,
      staleTime: 300_000,
    })),
  });
  const byId = new Map(unique.map((id, i) => [id, results[i]]));
  return (id) => {
    const known = listed.get(id);
    if (known) return studentName(known);
    const r = byId.get(id);
    if (r?.data) return studentName(r.data);
    return r?.isError ? `${id.slice(0, 8)}…` : '…';
  };
}

/** ponytail: first 100 rows; page through if a school passes 100 classes. */
function useNames(key: string, path: string) {
  const query = useApiQuery<ListResponse<{ id: string; name: string }>>([key, 'names'], path, { page_size: '100' });
  const byId = new Map((query.data?.data ?? []).map((r) => [r.id, r.name]));
  return (id: string) => byId.get(id) ?? (query.isPending ? '…' : '—');
}

export const useClassNames = () => useNames('structures', '/api/v1/academics/structures');
export const useBuildingNames = () => useNames('hostel-buildings', '/api/v1/hostel/buildings');
export const useSubjectNames = () => useNames('subjects', '/api/v1/academics/subjects');

/** ponytail: numbers for the newest 100 invoices; older ones read
 *  "View invoice". An invoice_number on the payment is the upgrade. */
export function useInvoiceNumbers(): (id: string) => string {
  const query = useApiQuery<ListResponse<Invoice>>(['invoices', 'numbers'], '/api/v1/finance/invoices', { page_size: '100' });
  const byId = new Map((query.data?.data ?? []).map((i) => [i.id, i.invoice_number]));
  return (id) => byId.get(id) ?? (query.isPending ? '…' : 'View invoice');
}
