import {useState,useEffect,useRef,useCallback} from 'react';
import {LayoutDashboard,ScanLine,Users,QrCode,FileText,Settings,ArrowUpRight,ArrowRight,Plus,Search,Download,X,Check,Clock,CheckCircle2,ChevronRight,GraduationCap,School,Camera,Upload,LogIn,LogOut,Printer,ShieldCheck,AlertCircle,Menu,XCircle,RefreshCw,BookOpen,UserCheck,MoreHorizontal} from 'lucide-react';
import type { Account } from './AuthGate';
import { apiJSON, idValidity, useDialog } from './api';
import WeeklySchedule, { validateWeeklySchedule } from './WeeklySchedule';
import Pagination, { usePagination } from './Pagination';
import ClassReport from './ClassReport';
import BatchQR from './BatchQR';
import UserManagement from './UserManagement';
import AttendanceManagement from './AttendanceManagement';
import GateManualStatus from './GateManualStatus';
import ScanStation from './ScanStation';
import StudentImport from './StudentImport';
import { Avatar, PeopleDirectory, PersonForm, initials, type StudentProfile, type StudentProfiles } from './PeopleDirectory';
import { roleLabel, type Person, type RecordItem, type SchoolSettings } from './attendance';
const nav=[['overview','Ringkasan',LayoutDashboard],['scan','Pindai absensi',ScanLine],['people','Murid, guru & staf',Users],['cards','Kartu QR',QrCode],['reports','Rekap absensi',FileText],['settings','Pengaturan',Settings]] as const;
const initial={people:[] as Person[],attendance:[] as RecordItem[],settings:{school:'Sekolah Kita',student_time:'07:00',teacher_time:'06:45',student_departure_time:'13:00',teacher_departure_time:'14:00',timezone:'Asia/Jakarta',weekly:[]} as SchoolSettings,today:''};
function QR({p,size=170}:{p:Person,size?:number}){const [src,setSrc]=useState('');useEffect(()=>{let on=true;import('qrcode').then(m=>m.default.toDataURL('HADIR:'+p.token,{width:size*2,margin:2,color:{dark:'#153f39',light:'#ffffff'},errorCorrectionLevel:'M'})).then(s=>on&&setSrc(s)).catch(()=>{});return()=>{on=false}},[p.token,size]);return src?<img className="qr-image" src={src} width={size} height={size} alt={'QR unik '+p.name}/>:<span className="qr-placeholder" style={{width:size,height:size}}/>}
export default function Dashboard({user,logout,logoutBusy,authError}:{user:Account;logout:()=>void;logoutBusy:boolean;authError:string}){
 const [data,setData]=useState(initial),[page,setPage]=useState(user.role==='petugas'?'scan':'overview'),[loading,setLoading]=useState(true),[error,setError]=useState(''),[toast,setToast]=useState<{type:'error'|'success';msg:string}|null>(null),[busy,setBusy]=useState(false),[clock,setClock]=useState(new Date()),[search,setSearch]=useState(''),[role,setRole]=useState('all'),[group,setGroup]=useState('all'),[mobile,setMobile]=useState(false);
 const [employeeFilter,setEmployeeFilter]=useState('all'),[parallelFilter,setParallelFilter]=useState('all');
 const [personModal,setPersonModal]=useState<Partial<Person>|null>(null),[card,setCard]=useState<Person|null>(null),[reportFrom,setReportFrom]=useState(''),[reportTo,setReportTo]=useState(''),[settings,setSettings]=useState(initial.settings);
 const cardDlg=useDialog<HTMLDivElement>(Boolean(card),()=>setCard(null));
 const [profiles, setProfiles] = useState<StudentProfiles | null>(null);
 const [profileError, setProfileError] = useState('');
 const [profileRevision, setProfileRevision] = useState(0);
 useEffect(() => {
   if (!['people', 'reports'].includes(page) || user.role === 'petugas') return;
   const controller = new AbortController();
   setProfileError('');
   apiJSON<{ students: (StudentProfile & { id: string })[] }>('/api/students', { signal: controller.signal })
     .then(({ students }) => {
       if (!controller.signal.aborted) setProfiles(Object.fromEntries(students.map(({ id, ...profile }) => [id, profile])));
     })
     .catch(error => {
       if (!controller.signal.aborted) {
         setProfiles(null);
         setProfileError(error.message || 'Biodata murid gagal dimuat.');
       }
     });
   return () => controller.abort();
 }, [page, user.role, profileRevision]);
 const cutoff=(()=>{if(!data.today)return '';const d=new Date(data.today+'T12:00:00Z');d.setUTCDate(d.getUTCDate()-119);return d.toISOString().slice(0,10)})();
 const qs=page==='reports'&&reportFrom&&reportTo&&cutoff&&reportFrom<cutoff?`?from=${reportFrom}&to=${reportTo}`:'';
 const note=(msg:string,type:'error'|'success'='success')=>setToast({type,msg});
 const load=useCallback(async()=>{try{const d:any=await apiJSON('/api/hadir'+qs,undefined,'Data gagal dimuat.');setData(d);setError('');setReportFrom(x=>x||d.today);setReportTo(x=>x||d.today)}catch(e:any){setError(e.message||'Data gagal dimuat.')}finally{setLoading(false)}},[qs]);
 useEffect(()=>{load();const t=setInterval(()=>{if(!document.hidden)load()},20000),c=setInterval(()=>setClock(new Date()),1000),v=()=>{if(!document.hidden)load()};document.addEventListener('visibilitychange',v);return()=>{clearInterval(t);clearInterval(c);document.removeEventListener('visibilitychange',v)}},[load]);
 useEffect(()=>{setSettings(data.settings)},[data.settings.school,data.settings.student_time,data.settings.teacher_time,data.settings.student_departure_time,data.settings.teacher_departure_time,data.settings.timezone,JSON.stringify(data.settings.weekly)]);
 useEffect(()=>{if(toast){const t=setTimeout(()=>setToast(null),5000);return()=>clearTimeout(t)}},[toast]);
 function go(p:string){if(user.role==='petugas'&&p!=='scan')return;setPage(p);setEmployeeFilter('all');setParallelFilter('all');setSearch('');setRole('all');setGroup('all');setMobile(false);if(p!=='people'){setProfiles(null);setProfileError('')}}
 async function post(body:any,refresh=true){setBusy(true);try{const d:any=await apiJSON('/api/hadir',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});if(refresh)await load();if(d.message)note(d.message);return d}catch(e:any){note(e.message||'Terjadi kesalahan.','error');return null}finally{setBusy(false)}}
 const active=data.people.filter(p=>p.active),todayRecords=data.attendance.filter(a=>a.day===data.today&&active.some(p=>p.id===a.person_id)),today=todayRecords.filter(a=>a.arrived),absences=todayRecords.filter(a=>!a.arrived),students=active.filter(p=>p.role==='murid'),teachers=active.filter(p=>p.role==='guru'),arrived=today.length,late=today.filter(a=>a.status==='Terlambat').length,unrecorded=Math.max(0,active.length-todayRecords.length),percent=active.length?Math.round(arrived/active.length*100):0;
 const dayCounts=data.attendance.filter(a=>a.arrived&&active.some(p=>p.id===a.person_id)).reduce((m:Record<string,number>,a)=>{m[a.day]=(m[a.day]||0)+1;return m},{});const maxDaily=Math.max(1,...Object.values(dayCounts));
 const filtered=data.people.filter(p=>(role==='all'||p.role===role)&&(group==='all'||p.group_name===group)&&(employeeFilter==='all'||(p.role==='guru'&&p.employee_category===employeeFilter))&&(parallelFilter==='all'||(p.role==='murid'&&(p.class_parallel||'')===parallelFilter))&&`${p.name} ${p.number} ${p.group_name}${page === 'people' ? ' ' + (profiles?.[p.id]?.nisn || '') : ''}`.toLowerCase().includes(search.trim().toLowerCase()));
 const directoryPaging = usePagination(filtered, JSON.stringify([search,role,group,employeeFilter,parallelFilter,page]));
 const cardPeople = filtered.filter(person => person.active);
 const cardPaging = usePagination(cardPeople, JSON.stringify([search,role,group,employeeFilter,parallelFilter,page]));
 const exportQuery = new URLSearchParams({q:search.trim(), group:group==='all'?'':group, parallel:parallelFilter==='all'?'*':parallelFilter, employee_category:employeeFilter}).toString();
 const time=(x?:string|null)=>x?new Intl.DateTimeFormat('id-ID',{timeZone:data.settings.timezone,hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).format(new Date(x)):'—';
 const dateLabel=new Intl.DateTimeFormat('id-ID',{timeZone:data.settings.timezone,weekday:'long',day:'numeric',month:'long',year:'numeric'}).format(clock);
 async function downloadQR(p:Person){const QRCode=(await import('qrcode')).default;const url=await QRCode.toDataURL('HADIR:'+p.token,{width:1000,margin:4,errorCorrectionLevel:'M'});const link=document.createElement('a');link.href=url;link.download='QR-'+p.number+'.png';link.click()}
 const inDirectory = page === 'people';
 const directoryRole = inDirectory ? role : 'all';
 const searchLabel = directoryRole === 'murid' ? 'Cari nama, NIS Lokal, atau NISN'
   : directoryRole === 'guru' ? 'Cari nama guru atau NIP'
   : inDirectory ? 'Cari nama, NIS Lokal, NISN, atau NIP' : 'Cari nama atau nomor induk';
 const groupLabel = directoryRole === 'murid' ? 'Kelas' : directoryRole === 'guru' ? 'Bagian' : 'Kelas atau bagian';
 const groups = [...new Set(data.people
   .filter(person => directoryRole === 'all' || person.role === directoryRole)
   .map(person => person.group_name))].sort();
 const filters = <div className="filters">
   <div className="searchbox"><Search size={17} aria-hidden="true"/><input type="search" aria-label={searchLabel} placeholder={searchLabel + '…'} value={search} onChange={event => setSearch(event.target.value)}/></div>
   {(role==='guru'||page==='cards')&&<select aria-label="Kategori pegawai" value={employeeFilter} onChange={event=>setEmployeeFilter(event.target.value)}><option value="all">Semua kategori pegawai</option><option value="guru">Guru</option><option value="staf">Staf nonpengajar</option></select>}
   {(role==='murid'||page==='cards')&&<select aria-label="Filter paralel" value={parallelFilter} onChange={event=>setParallelFilter(event.target.value)}><option value="all">Semua paralel</option>{[...new Set(data.people.filter(p=>p.role==='murid'&&(group==='all'||p.group_name===group)).map(p=>p.class_parallel||''))].sort().map(value=><option key={value} value={value}>{value||'Paralel belum diisi'}</option>)}</select>}
   {!inDirectory && <select aria-label="Jenis peserta" value={role} onChange={event => selectDirectoryRole(event.target.value)}>
     <option value="all">Semua jenis</option><option value="murid">Murid</option><option value="guru">Guru & Staf</option>
   </select>}
   <select aria-label={groupLabel} value={group} onChange={event => {setGroup(event.target.value);setParallelFilter('all')}}>
     <option value="all">{directoryRole === 'all' ? 'Semua kelas / bagian' : 'Semua ' + groupLabel.toLowerCase()}</option>
     {groups.map(name => <option key={name}>{name}</option>)}
   </select>
 </div>;
 function selectDirectoryRole(nextRole: string) {
 setEmployeeFilter('all');setParallelFilter('all');
   setRole(nextRole);
   setGroup('all');
 }
 function empty(title:string,description:string,action?:()=>void,label='Tambah data'){return <div className="empty"><span><Users size={30}/></span><h3>{title}</h3><p>{description}</p>{action&&<button className="btn" onClick={action}><Plus size={16}/>{label}</button>}</div>}
 const currentTitle=nav.find(n=>n[0]===page)?.[1];
 const visibleNav=user.role==='petugas'?nav.filter(n=>n[0]==='scan'):nav;
 return <div className="app-shell">
 <aside className={'sidebar '+(mobile?'open':'')}><a className="brand" href="#" onClick={e=>{e.preventDefault();go(user.role==='petugas'?'scan':'overview')}}><span className="brand-icon"><QrCode size={25}/></span>hadir<span className="brand-dot">.</span></a><div className="workspace"><span className="school-icon"><School size={20}/></span><div><strong>{data.settings.school}</strong><small>Manajemen kehadiran</small></div></div><div className="navlabel">RUANG KERJA</div><nav>{visibleNav.slice(0,5).map(([key,label,Icon])=><button key={key} className={page===key?'selected':''} onClick={()=>go(key)}><Icon size={19}/>{label}{key==='scan'&&<span className="nav-new">QR</span>}</button>)}</nav><div className="sidebar-bottom"><div className="help-card"><ShieldCheck size={22}/><strong>Satu kartu, satu identitas.</strong><p>QR unik untuk kedatangan yang lebih tertib.</p></div><nav>{user.role!=='petugas'&&<button className={page==='settings'?'selected':''} onClick={()=>go('settings')}><Settings size={19}/>Pengaturan</button>}</nav><div className="profile"><span className="admin-avatar">P</span><div><strong>{user.name}</strong><small>{roleLabel(user.role)}</small></div><ShieldCheck size={16}/></div></div></aside>
 <div className="main-shell"><header className="topbar"><div className="breadcrumb"><button className="mobile-menu" aria-label="Buka navigasi" aria-expanded={mobile} onClick={()=>setMobile(!mobile)}><Menu size={22}/></button><span>Ruang kerja</span><ChevronRight size={14}/><strong>{currentTitle}</strong></div><div className="top-right"><span className="live-dot"/> <span>Sistem absensi</span><div className="top-separator"/><span className="admin-avatar small">{initials(user.name)}</span><button className="logout-btn" aria-label="Keluar dari akun" title="Keluar" disabled={logoutBusy} onClick={logout}><LogOut size={17}/></button></div></header>
 <main className={page==='scan'?'scan-main':''}>{page!=='scan'&&<div className="heading"><div><div className="eyebrow">{page==='overview'?'SELAMAT DATANG DI HADIR':page==='scan'?'POS KEHADIRAN':page==='people'?'DIREKTORI SEKOLAH':page==='cards'?'IDENTITAS DIGITAL':page==='reports'?'LAPORAN KEHADIRAN':'PREFERENSI SEKOLAH'}</div><h1>{page==='overview'?'Hari yang baik dimulai dari hadir.':currentTitle}</h1><p>{page==='overview'?'Pantau kedatangan murid dan guru, dalam satu tempat.':page==='scan'?'Pindai kartu, cocokkan identitas, lalu catat kehadiran.':page==='people'?'Kelola identitas dan kartu unik untuk warga sekolah.':page==='cards'?'Kartu siap dicetak atau disimpan di ponsel.':page==='reports'?'Telusuri kehadiran dan unduh laporan yang Anda butuhkan.':'Sesuaikan identitas sekolah dan aturan jam masuk.'}</p></div><div className="heading-right">{page==='overview'?<span className="date-pill"><Clock size={16}/>{dateLabel}</span>:page==='people'?<button className="btn" onClick={()=>setPersonModal({role:role==='guru'?'guru':'murid'})}><Plus size={18}/>Tambah data</button>:null}</div></div>}
 {authError&&<div className="error-banner" role="alert"><AlertCircle size={19}/>{authError}</div>}
 {error&&<div className="error-banner"><AlertCircle size={19}/>{error}<button onClick={load}>Coba lagi</button></div>}
 {loading?<div className="loading"><RefreshCw className="spin"/>Memuat data sekolah…</div>:<>
 {page==='overview'&&<>
 <div className="stats"><div className="stat-card"><div className="stat-label">Total murid<GraduationCap size={20}/></div><div className="stat-number">{students.length}<span>murid</span></div><small><span className="mini-dot"/>Terdaftar aktif</small></div><div className="stat-card"><div className="stat-label">Total guru<BookOpen size={19}/></div><div className="stat-number">{teachers.length}<span>guru</span></div><small><span className="mini-dot blue"/>Terdaftar aktif</small></div><div className="stat-card highlight"><div className="stat-label">Sudah hadir<UserCheck size={20}/></div><div className="stat-number">{arrived}<span>dari {active.length} orang</span></div><small><CheckCircle2 size={13}/> {percent}% kehadiran hari ini</small></div><div className="stat-card"><div className="stat-label">Belum absen<Clock size={19}/></div><div className="stat-number">{unrecorded}<span>orang</span></div><small>{late>0?<><span className="mini-dot amber"/>{late} kedatangan terlambat</>:<><span className="mini-dot amber"/>Menunggu kedatangan</>}</small></div></div>
 {absences.length>0&&<div className="absence-strip">{['Izin','Sakit','Alpa'].map(status=><span key={status}>{status} <strong>{absences.filter(a=>a.status===status).length}</strong></span>)}<small>Status ini tidak dihitung sebagai hadir.</small></div>}
 <div className="dashboard-grid"><section className="hero-scan"><div className="hero-content"><span className="pill-dark"><span/>GERBANG SEKOLAH</span><h2>Datang. Pindai.<br/>Tercatat.</h2><p>Datang lebih awal, supaya ada waktu bersiap sebelum kegiatan dimulai.</p><button className="btn btn-white" onClick={()=>go('scan')}><ScanLine size={18}/>Mulai pindai<ArrowUpRight size={18}/></button><div className="hero-foot"><ShieldCheck size={14}/>Kode unik untuk murid & guru</div></div><div className="hero-art" aria-hidden="true"><div className="orbit o1"/><div className="orbit o2"/><div className="floating-card"><div className="fake-school"><span/><i/><i/></div><div className="art-qr"><QrCode strokeWidth={1.3} size={125}/></div><div className="fake-name"/><div className="fake-detail"/></div><div className="scan-line"/><div className="success-chip"><CheckCircle2 size={17}/><div>Siap hadir<small>Satu pindai saja.</small></div></div></div></section>
 <section className="panel arrival-summary"><div className="section-head"><h2>Kehadiran hari ini</h2><span className="muted">{time(clock.toISOString())}</span></div><div className="donut-wrap"><div className="donut" style={{background:`conic-gradient(#217668 ${percent}%,#edf1ed 0)`}}><div><strong>{percent}<sup>%</sup></strong><small>tingkat kehadiran</small></div></div></div><div className="legend"><div><span className="legend-dot"/>Murid<strong>{today.filter(a=>students.some(p=>p.id===a.person_id)).length}<small> / {students.length}</small></strong></div><div><span className="legend-dot teacher-dot"/>Guru<strong>{today.filter(a=>teachers.some(p=>p.id===a.person_id)).length}<small> / {teachers.length}</small></strong></div></div></section></div>
 <div className="dashboard-bottom"><section className="panel activity"><div className="section-head"><div><h2>Kedatangan terbaru</h2><p>Aktivitas absensi di gerbang hari ini</p></div><button className="text-btn" onClick={()=>go('reports')}>Lihat rekap<ArrowRight size={15}/></button></div>{today.length?<div className="table-scroll"><table><thead><tr><th>Nama</th><th>Kelas / bagian</th><th>Masuk</th><th>Status</th></tr></thead><tbody>{today.slice(0,5).map(a=>{const p=active.find(p=>p.id===a.person_id)!;return <tr key={a.id}><td><div className="person-cell"><Avatar p={p}/><div><strong>{p.name}</strong><small>{p.role==='guru'?'Guru':'Murid'}</small></div></div></td><td>{p.group_name}</td><td className="mono">{time(a.arrived)}</td><td><span className={'badge '+(a.status==='Terlambat'?'warning':'')}>{a.status}</span></td></tr>})}</tbody></table></div>:<div className="empty compact"><span><ScanLine size={25}/></span><h3>Gerbang siap menyambut.</h3><p>Kedatangan pertama akan muncul di sini.</p><button className="text-btn" onClick={()=>go('scan')}>Buka pemindai<ArrowRight size={15}/></button></div>}</section><section className="panel trend"><div className="section-head"><div><h2>7 hari terakhir</h2><p>Jumlah kehadiran yang tercatat</p></div><span className="chart-icon"><LayoutDashboard size={18}/></span></div><div className="chart">{Array.from({length:7},(_,i)=>{const d=new Date(data.today+'T12:00:00Z');d.setUTCDate(d.getUTCDate()-6+i);const day=d.toISOString().slice(0,10),n=dayCounts[day]||0,max=maxDaily;return <div className="bar-col" key={day} title={day+': '+n+' hadir'}><span>{n}</span><div className={'bar '+(i===6?'current':'')} style={{height:Math.max(4,n/max*110)}}/><small>{new Intl.DateTimeFormat('id-ID',{weekday:'short',timeZone:'UTC'}).format(d)}</small></div>})}</div><div className="chart-footer"><span className="mini-dot"/>Murid dan guru · berdasarkan data absensi</div></section></div>
 {!data.people.length&&<div className="onboard"><div><span className="step-circle">1</span><div><strong>Mulai dengan data warga sekolah</strong><p>Tambahkan murid dan guru untuk membuat kartu QR pertama.</p></div></div><button className="btn" onClick={()=>{go('people');setPersonModal({role:'murid'})}}>Tambah data pertama<Plus size={17}/></button></div>}
 <div className="bottom-note"><ShieldCheck size={14}/>Setiap QR berisi kode identitas unik, tanpa nama atau data pribadi di dalamnya.</div></>}
 {page==='scan'&&<ScanStation onRecorded={load}/>}
 {page === 'people' && <section className="panel directory">
   <div className="section-head"><div className="tabs">
     <button onClick={() => selectDirectoryRole('all')} aria-pressed={role === 'all'} className={role === 'all' ? 'active' : ''}>Semua <span>{data.people.length}</span></button>
     <button onClick={() => selectDirectoryRole('murid')} aria-pressed={role === 'murid'} className={role === 'murid' ? 'active' : ''}>Murid</button>
     <button onClick={() => selectDirectoryRole('guru')} aria-pressed={role === 'guru'} className={role === 'guru' ? 'active' : ''}>Guru & Staf</button>
   </div></div>
   {(role === 'murid' || role === 'guru') && user.role !== 'petugas' && <StudentImport kind={role} exportQuery={exportQuery} disabled={busy} onImported={async () => {
     setProfiles(null);
     setProfileRevision(n => n + 1);
     await load();
   }}/>}
   {filters}
   {profileError && <div className="error-banner" role="alert">{profileError}<button onClick={() => setProfileRevision(n => n + 1)}>Muat ulang biodata</button></div>}
   {role === 'murid' && !profiles
     ? (!profileError && <div className="loading" role="status">Memuat biodata murid…</div>)
     : filtered.length ? <PeopleDirectory people={directoryPaging.items} role={role} profiles={profiles} busy={busy}
       onCard={setCard} onEdit={setPersonModal} onToggle={p => {
         if (confirm((p.active ? 'Nonaktifkan' : 'Aktifkan') + ' ' + p.name + '?')) post({ action: 'active', id: p.id, active: !p.active });
       }}/>
     : empty(data.people.length ? 'Tidak ada hasil pencarian' : 'Belum ada warga sekolah',
       data.people.length ? 'Coba kata kunci atau filter lainnya.' : 'Daftarkan murid dan guru. Setiap orang akan mendapatkan kode QR unik.',
       () => setPersonModal({ role: role === 'guru' ? 'guru' : 'murid' }))}
   <Pagination total={filtered.length} page={directoryPaging.page} onChange={directoryPaging.setPage} label="Halaman direktori"/>
 </section>}
 {page==='cards'&&<><div className="notice"><QrCode size={19}/><div><strong>Simpan di ponsel atau cetak kartu.</strong><p>Pilih kartu untuk mencetak atau mengunduh QR. Petugas memindai kartu ini saat kedatangan.</p></div></div><section className="panel">{filters}<BatchQR people={filtered} school={data.settings.school}/>{filtered.filter(p=>p.active).length?<div className="cards-grid">{cardPaging.items.map(p=><button className="mini-id" key={p.id} onClick={()=>setCard(p)}><div className="id-top"><span>hadir.</span><small>{p.role==='guru'?(p.employee_category==='staf'?'STAF':'GURU'):'MURID'}</small></div><QR p={p} size={126}/><h3>{p.name}</h3><p>{p.number} · {p.group_name}</p><div className="mini-id-foot">Lihat & cetak kartu<ArrowUpRight size={15}/></div></button>)}</div>:empty('Kartu QR belum tersedia','Tambahkan data murid atau guru terlebih dahulu.',()=>{go('people');setPersonModal({role:'murid'})})}<Pagination total={cardPeople.length} page={cardPaging.page} onChange={cardPaging.setPage} label="Halaman kartu QR"/></section></>}
 {page==='settings'&&<div className="settings-grid"><form className="panel settings-form" {...idValidity} onSubmit={async e=>{e.preventDefault();if(user.role==='pengelola'){const problem=validateWeeklySchedule(settings.weekly);if(problem){note(problem,'error');return}await post({action:'settings',...settings})}}}><div className="section-head"><div><h2>Identitas & jam sekolah</h2><p>Jam keterlambatan mengikuti zona waktu sekolah.</p></div><School size={23}/></div><label>Nama sekolah<input value={settings.school} disabled={user.role!=='pengelola'} maxLength={100} onChange={e=>setSettings({...settings,school:e.target.value})} required/></label><WeeklySchedule week={settings.weekly} disabled={user.role!=='pengelola'} onChange={weekly=>setSettings({...settings,weekly})}/>
 <label>Zona waktu<select value={settings.timezone} disabled={user.role!=='pengelola'} onChange={e=>setSettings({...settings,timezone:e.target.value})}><option value="Asia/Jakarta">WIB — Jakarta</option><option value="Asia/Makassar">WITA — Makassar</option><option value="Asia/Jayapura">WIT — Jayapura</option></select></label><p className="field-note">{user.role==='operator'&&'Hanya Super Admin yang dapat mengubah pengaturan. '}Atur hari aktif dan jam tiap kategori. Jadwal tersimpan berlaku mulai hari ini. Jam pulang menjadi acuan informasi jadwal.</p><button className="btn" disabled={busy||user.role!=='pengelola'}><Check size={17}/>Simpan pengaturan</button></form><aside><section className="panel demo-panel"><h2>Jelajahi dengan data contoh</h2><p>Tambahkan 12 murid dan 3 guru fiktif untuk mencoba kartu dan pemindai. Tidak ada kehadiran otomatis yang dibuat.</p><button className="btn secondary full" disabled={busy} onClick={()=>post({action:'demo'})}><Plus size={16}/>Tambahkan data contoh</button>{data.people.some(p=>p.demo)&&<button className="text-btn danger full" disabled={busy} onClick={()=>{if(confirm('Hapus semua data contoh beserta absensi contohnya? Data asli tidak dihapus.'))post({action:'clearDemo'})}}>Hapus data contoh</button>}</section><div className="tip"><ShieldCheck size={20}/><div><strong>Kartu adalah identitas</strong><p>QR bersifat tetap dan bisa disalin. Petugas perlu memeriksa pemegang kartu. QR sendiri tidak membuktikan kehadiran fisik.</p></div></div></aside></div>}
 {page==='scan'&&user.role==='petugas'&&<GateManualStatus today={data.today} onSaved={load}/>}
 {page==='reports'&&<ClassReport people={data.people} today={data.today} from={reportFrom} to={reportTo} onPeriodChange={(from,to)=>{setReportFrom(from);setReportTo(to)}} revision={JSON.stringify(data.attendance)}/> }
 {page==='reports'&&profileError&&<p className="account-error" role="alert">{profileError}<button onClick={()=>setProfileRevision(n=>n+1)}>Muat ulang biodata</button></p>}
 {page==='reports'&&<AttendanceManagement people={data.people} profiles={profiles} records={data.attendance} settings={data.settings} today={data.today} role={user.role} from={reportFrom} to={reportTo} onSaved={load}/>}
 </>}
 {user.role==='pengelola'&&page==='settings'&&<UserManagement currentUserId={user.id}/>}
 <footer><span>hadir<span className="brand-dot">.</span><small>Setiap kehadiran berarti.</small></span><small>Absensi sekolah · Murid, guru & staf</small></footer></main></div>
 {toast&&<div role={toast.type==='error'?'alert':'status'} className={'toast '+(toast.type==='error'?'toast-error':'')}>{toast.type==='error'?<XCircle size={20}/>:<CheckCircle2 size={20}/>}<span>{toast.msg}</span><button aria-label="Tutup pemberitahuan" onClick={()=>setToast(null)}><X size={17}/></button></div>}
 {personModal && <PersonForm person={personModal} profile={personModal.id ? profiles?.[personModal.id] : undefined}
   busy={busy} onClose={() => setPersonModal(null)} onSave={async action => {
     if (await post(action)) {
       setPersonModal(null);
       setProfiles(null);
       setProfileRevision(n => n + 1);
     }
   }}/>}
 {card&&<div className="modal-backdrop" onMouseDown={e=>{if(e.target===e.currentTarget)setCard(null)}}><div className="modal card-modal" ref={cardDlg} role="dialog" aria-modal="true" aria-label="Kartu identitas QR"><div className="modal-head"><h2>Kartu identitas QR</h2><button className="icon-btn" aria-label="Tutup kartu" onClick={()=>setCard(null)}><X size={20}/></button></div><div className="print-card"><div className="id-header"><span>hadir.</span><School size={22}/></div><p className="id-school">{data.settings.school}</p><span className="id-role">KARTU {card.role==='guru'?(card.employee_category==='staf'?'STAF':'GURU'):'MURID'}</span><QR p={card} size={210}/><h2>{card.name}</h2><p className="id-number">{card.number}</p><p>{card.group_name}</p><div className="id-footer">Tunjukkan kartu ini kepada petugas gerbang.</div></div><details className="card-code"><summary>Lihat kode kartu</summary><input aria-label="Kode unik kartu" readOnly value={'HADIR:'+card.token}/></details><div className="modal-actions"><button className="btn secondary" onClick={async()=>{try{await navigator.clipboard.writeText('HADIR:'+card.token);note('Kode kartu berhasil disalin.')}catch{note('Browser tidak mengizinkan penyalinan. Gunakan unduh QR.','error')}}}>Salin kode</button><button className="btn secondary" onClick={()=>downloadQR(card)}><Download size={16}/>Unduh QR</button><button className="btn" onClick={()=>window.print()}><Printer size={16}/>Cetak kartu</button></div><small className="field-note">QR tidak memuat data pribadi. Hindari membagikan kartu kepada orang lain.</small></div></div>}
 </div>
}
