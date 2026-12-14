import { useState } from 'react';
import type { Person } from './attendance';
import type { StudentProfiles } from './PeopleDirectory';
import Pagination, { usePagination } from './Pagination';

export default function PersonPicker({ people, profiles, value, onChange, label, disabled = false }: {
  people: Person[]; profiles: StudentProfiles | null; value: string; onChange: (id: string) => void; label: string; disabled?: boolean;
}) {
  const [kind, setKind] = useState(people.find(person => person.id === value)?.role || 'murid');
  const [grade, setGrade] = useState(people.find(person => person.id === value && person.role === 'murid')?.group_name || '');
  const [search, setSearch] = useState('');
  const query = search.trim().toLowerCase();
  const candidates = people.filter(person => person.role === kind && (kind !== 'murid' || person.group_name === grade) && `${person.name} ${person.number} ${profiles?.[person.id]?.nisn || ''}`.toLowerCase().includes(query));
  const paging = usePagination(candidates, kind + '|' + grade + '|' + query);
  const selected = people.find(person => person.id === value);
  const grades = [...new Set(people.filter(person => person.role === 'murid').map(person => person.group_name))].sort();
  return <fieldset className="person-picker" disabled={disabled}>
    <legend>{label}</legend>
    <label>Kategori peserta<select aria-label="Kategori peserta" value={kind} onChange={event => { setKind(event.target.value); setGrade(''); setSearch(''); onChange(''); }}><option value="murid">Murid</option><option value="guru">Guru & Staf</option></select></label>
    {kind === 'murid' && <label>Kelas peserta<select aria-label="Kelas peserta" value={grade} onChange={event => { setGrade(event.target.value); setSearch(''); onChange(''); }}><option value="">Pilih kelas</option>{grades.map(item => <option key={item}>{item}</option>)}</select></label>}
    <label>{kind === 'murid' ? 'Cari nama, NISN atau NIS Lokal' : 'Cari nama atau NIP'}<input type="search" value={search} disabled={disabled || (kind === 'murid' && !grade)} onChange={event => { setSearch(event.target.value); onChange(''); }}/></label>
    {!selected && (kind !== 'murid' || grade) && <>
      <ul className="person-results" aria-label={'Hasil ' + label.toLowerCase()}>{paging.items.map(person => <li key={person.id}><button type="button" aria-pressed={value === person.id} onClick={() => onChange(person.id)}>
        <strong>{person.name}</strong><span>{person.number}{profiles?.[person.id]?.nisn ? ' · NISN ' + profiles[person.id].nisn : ''} · {person.group_name}{person.class_parallel ? ' / ' + person.class_parallel : ''}{person.role === 'guru' ? ' · ' + (person.employee_category === 'staf' ? 'Staf' : 'Guru') : ''}{!person.active ? ' · Nonaktif' : ''}</span>
      </button></li>)}</ul>
      <Pagination total={candidates.length} page={paging.page} onChange={paging.setPage} label={'Halaman ' + label.toLowerCase()}/>
      {!candidates.length && <p className="field-note">Peserta tidak ditemukan.</p>}
    </>}
    {selected && <div className="selected-person" role="status">
      <strong>Terpilih {selected.name} · {selected.number}</strong>
      <button type="button" className="text-btn" onClick={() => onChange('')}>Ubah peserta</button>
    </div>}
  </fieldset>;
}
