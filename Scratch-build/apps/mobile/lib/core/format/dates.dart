/// The one place dates are formatted for display: `10 Nov 2026`.
const List<String> _months = [
  'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec',
];

/// `10 Nov 2026` for a [DateTime].
String formatDate(DateTime value) =>
    '${value.day} ${_months[value.month - 1]} ${value.year}';

/// `2026-11-10` or a full ISO timestamp becomes `10 Nov 2026`.
/// Empty or unparsable input is returned as-is, never dropped.
String formatIsoDate(String iso) {
  final parsed = DateTime.tryParse(iso);
  if (parsed == null) return iso;
  return formatDate(parsed);
}
