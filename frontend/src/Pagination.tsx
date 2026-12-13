import { useState } from 'react';

export const pageSize = 20;

export function usePagination<T>(items: T[], resetKey = '') {
  const [selection, setSelection] = useState({ key: resetKey, page: 1 });
  if (selection.key !== resetKey) setSelection({ key: resetKey, page: 1 });
  const lastPage = Math.max(1, Math.ceil(items.length / pageSize));
  const page = selection.key === resetKey ? Math.min(selection.page, lastPage) : 1;
  return {
    page,
    items: items.slice((page - 1) * pageSize, page * pageSize),
    setPage: (next: number) => setSelection({ key: resetKey, page: next }),
  };
}

export default function Pagination({ total, page, onChange, label, disabled = false }: {
  total: number; page: number; onChange: (page: number) => void; label: string; disabled?: boolean;
}) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  return <nav className="pagination" aria-label={label}>
    <span aria-live="polite">{total ? (page - 1) * pageSize + 1 : 0}–{Math.min(page * pageSize, total)} dari {total}</span>
    {total > pageSize && <div>
      <button type="button" className="btn secondary" disabled={disabled || page <= 1} onClick={() => onChange(page - 1)}>Sebelumnya</button>
      <span>Halaman {page} dari {pages}</span>
      <button type="button" className="btn secondary" disabled={disabled || page >= pages} onClick={() => onChange(page + 1)}>Berikutnya</button>
    </div>}
  </nav>;
}
