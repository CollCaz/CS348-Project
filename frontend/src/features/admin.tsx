import { useState, type FormEvent } from "react";
import { Link } from "react-router";
import {
  createAmbulance, createDonation, createUser, getAmbulances, getAuditLogs, getDashboard,
  getDonations, getUsers, resetUserPassword, updateAmbulance, updateDonation, updateUser,
  type Ambulance, type Donation, type StaffUser,
} from "../api";
import { statusLabels, roleLabels } from "./labels";
import { Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { LocationUpdate } from "./LocationUpdate";

export function AdminConsole() {
  const [view, setView] = useState<"overview" | "staff" | "fleet" | "donations" | "audit">("overview");
  const dashboard = useLoad(() => getDashboard(), [], 15000);
  const tabs = [
    ["overview", "نظرة عامة"], ["staff", "الموظفون"], ["fleet", "المركبات"],
    ["donations", "التبرع بالدم"], ["audit", "سجل التدقيق"],
  ] as const;
  return <section>
    <h1 className="page-title">إدارة النظام</h1>
    <nav aria-label="أقسام الإدارة" className="tab-row">
      {tabs.map(([id, label]) => <button key={id} aria-current={view === id ? "page" : undefined} className="tab" onClick={() => setView(id)}>{label}</button>)}
      <Link className="tab" to="/staff/reports">البلاغات والإسناد</Link>
    </nav>
    {view === "overview" && <section><h2 className="page-title">مؤشرات التشغيل</h2><Loading active={dashboard.loading} hasData={dashboard.data !== null} />{Boolean(dashboard.error) && <ErrorMessage error={dashboard.error} onRetry={dashboard.refresh} />}{dashboard.data && <><div className="metric-grid">{Object.entries(dashboard.data.reports).map(([key, value]) => <article className="metric" key={key}><span>{statusLabels[key] ?? key}</span><strong>{value}</strong></article>)}</div><h3 className="mt-6 font-bold">الأسطول</h3><div className="metric-grid">{Object.entries(dashboard.data.fleet).map(([key, value]) => <article className="metric" key={key}><span>{fleetLabels[key] ?? key}</span><strong>{value}</strong></article>)}</div></>}</section>}
    {view === "staff" && <StaffManagement />}
    {view === "fleet" && <FleetManagement />}
    {view === "donations" && <DonationManagement />}
    {view === "audit" && <AuditView />}
  </section>;
}

const fleetLabels: Record<string, string> = {
  total: "إجمالي المركبات", operational: "صالحة للعمل", out_of_service: "خارج الخدمة",
  available: "متاحة للإسناد", active_assignments: "مهام نشطة",
};

const availabilityReasons: Record<string, string> = {
  out_of_service: "خارج الخدمة", unallocated: "غير مخصصة لمسعف", inactive: "حساب المسعف معطل",
  off_duty: "المسعف خارج المناوبة", missing_location: "لا يوجد موقع مسجل", busy: "في مهمة",
};

function allocationLabel(vehicle: Ambulance) {
  if (vehicle.responder_id !== null) return `(مخصصة لـ ${vehicle.responder_name})`;
  return vehicle.operational_status === "operational" ? "(غير مخصصة)" : "(غير مخصصة، خارج الخدمة)";
}

function StaffManagement() {
  const [page, setPage] = useState(1);
  const [roleFilter, setRoleFilter] = useState("");
  const [activeFilter, setActiveFilter] = useState("");
  const query = new URLSearchParams({ page: String(page) });
  if (roleFilter) query.set("role", roleFilter);
  if (activeFilter) query.set("active", activeFilter);
  const users = useLoad(() => getUsers(`?${query}`), [query.toString()], 15000);
  const ambulances = useLoad(() => getAmbulances("?limit=100"));
  const [notice, setNotice] = useState("");
  async function change(id: number, patch: Record<string, unknown>) {
    try { await updateUser(id, patch); users.refresh(); ambulances.refresh(); setNotice("تم تحديث الحساب."); }
    catch (error) { setNotice(error instanceof Error ? error.message : "تعذّر تحديث الحساب."); }
  }
  return <section><h2 className="page-title">حسابات الموظفين والتخصيص</h2>
    <div className="filter-row">
      <label>الدور<select className="form-input" value={roleFilter} onChange={(event) => { setRoleFilter(event.target.value); setPage(1); }}><option value="">الكل</option><option value="officer">موظف</option><option value="paramedic">مسعف</option><option value="admin">مدير</option></select></label>
      <label>الحالة<select className="form-input" value={activeFilter} onChange={(event) => { setActiveFilter(event.target.value); setPage(1); }}><option value="">الكل</option><option value="true">نشط</option><option value="false">معطل</option></select></label>
    </div>
    {notice && <Notice>{notice}</Notice>}<Loading active={users.loading} hasData={users.data !== null} />{Boolean(users.error) && <ErrorMessage error={users.error} onRetry={users.refresh} />}<Loading active={ambulances.loading} hasData={ambulances.data !== null} />{Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} onRetry={ambulances.refresh} />}
    <CreateStaff onCreated={() => users.refresh()} />
    {users.data?.items.length === 0 && <p>لا توجد حسابات تطابق التصفية.</p>}
    <div className="divide-y divide-slate-200">{users.data?.items.map((person) => <article className="list-row" key={person.id}>
      <h3 className="font-bold">{person.name} · {roleLabels[person.role]}</h3><p dir="ltr">{person.email} · {person.phone}</p>
      <label className="inline-flex items-center gap-2"><input type="checkbox" checked={person.is_active} onChange={(event) => change(person.id, { is_active: event.target.checked })} />حساب نشط</label>
      {person.role === "paramedic" && <label className="ms-5">المركبة<select className="form-input ms-2" value={person.responder?.ambulance?.id ?? ""} onChange={(event) => change(person.id, { ambulance_id: event.target.value ? Number(event.target.value) : null })}><option value="">بدون تخصيص</option>{ambulances.data?.items.map((vehicle) => <option key={vehicle.id} value={vehicle.id}>{vehicle.unit_number} {allocationLabel(vehicle)}</option>)}</select></label>}
      <ResetStaffPassword user={person} />
      <EditStaff user={person} onSaved={() => users.refresh()} />
    </article>)}</div>{users.data && <PageNav data={users.data} onPage={setPage} />}
  </section>;
}

function CreateStaff({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const formElement = event.currentTarget; const data = new FormData(formElement);
    setBusy(true); setMessage("");
    try {
      await createUser({ name: String(data.get("name")), email: String(data.get("email")), phone: String(data.get("phone")), password: String(data.get("password")), role: String(data.get("role")) as StaffUser["role"] });
      formElement.reset(); setMessage("تم إنشاء الحساب."); onCreated();
    } catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر إنشاء الحساب."); }
    finally { setBusy(false); }
  }
  return <details className="my-4"><summary className="cursor-pointer font-semibold">إضافة موظف</summary><form onSubmit={submit} className="form-grid mt-3">
    <label>الاسم<input required minLength={2} maxLength={100} name="name" className="form-input" /></label><label>البريد الإلكتروني<input required type="email" name="email" className="form-input" /></label><label>الهاتف<input required minLength={3} maxLength={20} name="phone" className="form-input" /></label><label>كلمة مرور مؤقتة<input required type="password" minLength={8} maxLength={128} name="password" className="form-input" /></label><label>الدور<select name="role" className="form-input"><option value="officer">موظف</option><option value="paramedic">مسعف</option><option value="admin">مدير</option></select></label><button className="action" disabled={busy}>إنشاء الحساب</button>
  </form>{message && <Notice>{message}</Notice>}</details>;
}

function ResetStaffPassword({ user }: { user: StaffUser }) {
  const [open, setOpen] = useState(false); const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const formElement = event.currentTarget; const data = new FormData(formElement); setBusy(true); setMessage("");
    try { await resetUserPassword(user.id, String(data.get("password"))); setMessage("تم تغيير كلمة المرور وإبطال الجلسات الحالية."); formElement.reset(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تغيير كلمة المرور."); }
    finally { setBusy(false); }
  }
  return <div className="mt-2"><button className="underline" onClick={() => setOpen(!open)}>{open ? "إخفاء" : "إعادة تعيين كلمة المرور"}</button>{open && <form onSubmit={submit} className="form-grid mt-2"><label>كلمة المرور الجديدة<input required type="password" minLength={8} maxLength={128} name="password" className="form-input" /></label><button disabled={busy} className="action">حفظ</button>{message && <Notice>{message}</Notice>}</form>}</div>;
}

function EditStaff({ user, onSaved }: { user: StaffUser; onSaved: () => void }) {
  const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const data = new FormData(event.currentTarget); setBusy(true); setMessage("");
    try { await updateUser(user.id, { name: data.get("name"), email: data.get("email"), phone: data.get("phone") }); setMessage("تم تحديث بيانات الموظف."); onSaved(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث الحساب."); }
    finally { setBusy(false); }
  }
  return <details className="mt-2"><summary className="cursor-pointer underline">تعديل بيانات الحساب</summary><form onSubmit={submit} className="form-grid mt-2"><label>الاسم<input required minLength={2} maxLength={100} name="name" defaultValue={user.name} className="form-input" /></label><label>البريد الإلكتروني<input required type="email" name="email" defaultValue={user.email} className="form-input" /></label><label>الهاتف<input required minLength={3} maxLength={20} name="phone" defaultValue={user.phone} className="form-input" /></label><button disabled={busy} className="action">حفظ التعديلات</button>{message && <Notice>{message}</Notice>}</form></details>;
}

function FleetManagement() {
  const [page, setPage] = useState(1);
  const ambulances = useLoad(() => getAmbulances(`?page=${page}`), [page], 15000);
  const [message, setMessage] = useState("");
  async function status(vehicle: Ambulance, value: Ambulance["operational_status"]) {
    try { await updateAmbulance(vehicle.id, { operational_status: value }); ambulances.refresh(); setMessage("تم تحديث حالة المركبة."); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث المركبة."); }
  }
  return <section><h2 className="page-title">إدارة الأسطول</h2>{message && <Notice>{message}</Notice>}<Loading active={ambulances.loading} hasData={ambulances.data !== null} />{Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} onRetry={ambulances.refresh} />}<CreateAmbulance onCreated={() => ambulances.refresh()} />
    {ambulances.data?.items.length === 0 && <p>لا توجد مركبات مسجلة.</p>}{ambulances.data?.items.map((vehicle) => <article className="list-row" key={vehicle.id}><h3 className="font-bold">{vehicle.unit_number} · {vehicle.plate_number}</h3><p>الحالة التشغيلية: {vehicle.operational_status === "operational" ? "صالحة للعمل" : "خارج الخدمة"} · {vehicle.available ? "متاحة" : availabilityReasons[vehicle.reason ?? ""] ?? "غير متاحة"}</p><p>المسعف: {vehicle.responder_name ?? "غير مخصص"}</p>{vehicle.latitude !== null && vehicle.longitude !== null && <p>آخر موقع مسجل: {vehicle.latitude}, {vehicle.longitude}{vehicle.location_updated_at && <> · <time dateTime={vehicle.location_updated_at}>{new Date(vehicle.location_updated_at).toLocaleString("ar-LY")}</time></>}</p>}<label>الحالة<select className="form-input ms-2" value={vehicle.operational_status} onChange={(event) => status(vehicle, event.target.value as Ambulance["operational_status"])}><option value="operational">صالحة للعمل</option><option value="out_of_service">خارج الخدمة</option></select></label><EditAmbulance vehicle={vehicle} onSaved={() => ambulances.refresh()} /><LocationUpdate ambulance={vehicle} onUpdated={() => ambulances.refresh()} /></article>)}{ambulances.data && <PageNav data={ambulances.data} onPage={setPage} />}
  </section>;
}

function EditAmbulance({ vehicle, onSaved }: { vehicle: Ambulance; onSaved: () => void }) {
  const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const data = new FormData(event.currentTarget); setBusy(true); setMessage("");
    try { await updateAmbulance(vehicle.id, { unit_number: String(data.get("unit_number")), plate_number: String(data.get("plate_number")) }); setMessage("تم تحديث المركبة."); onSaved(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث المركبة."); }
    finally { setBusy(false); }
  }
  return <details className="mt-3"><summary className="cursor-pointer underline">تعديل بيانات المركبة</summary><form onSubmit={submit} className="form-grid mt-2"><label>رقم الوحدة<input required maxLength={30} name="unit_number" defaultValue={vehicle.unit_number} className="form-input" /></label><label>رقم اللوحة<input required maxLength={30} name="plate_number" defaultValue={vehicle.plate_number} className="form-input" /></label><button className="action" disabled={busy}>حفظ</button></form>{message && <Notice>{message}</Notice>}</details>;
}

function CreateAmbulance({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const formElement = event.currentTarget; const form = new FormData(formElement); setBusy(true); setMessage("");
    try { await createAmbulance({ unit_number: String(form.get("unit_number")), plate_number: String(form.get("plate_number")) }); formElement.reset(); setMessage("تمت إضافة المركبة."); onCreated(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّرت إضافة المركبة."); }
    finally { setBusy(false); }
  }
  return <details className="my-4"><summary className="cursor-pointer font-semibold">إضافة مركبة</summary><form onSubmit={submit} className="form-grid mt-3"><label>رقم الوحدة<input required maxLength={30} name="unit_number" className="form-input" /></label><label>رقم اللوحة<input required maxLength={30} name="plate_number" className="form-input" /></label><button className="action" disabled={busy}>إضافة</button></form>{message && <Notice>{message}</Notice>}</details>;
}

function DonationManagement() {
  const [page, setPage] = useState(1);
  const donations = useLoad(() => getDonations(true, `?page=${page}`), [page], 15000);
  const [message, setMessage] = useState("");
  async function closeOrOpen(item: Donation) {
    try { await updateDonation(item.id, { status: item.status === "open" ? "closed" : "open" }); donations.refresh(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث الطلب."); }
  }
  return <section><h2 className="page-title">طلبات التبرع بالدم</h2>{message && <Notice>{message}</Notice>}<Loading active={donations.loading} hasData={donations.data !== null} />{Boolean(donations.error) && <ErrorMessage error={donations.error} onRetry={donations.refresh} />}<CreateDonation onCreated={() => donations.refresh()} />{donations.data?.items.length === 0 && <p>لا توجد طلبات مسجلة.</p>}{donations.data?.items.map((item) => <article className="list-row" key={item.id}><h3 className="font-bold">{item.blood_group} · {item.hospital}</h3><p>{item.description}</p><p dir="ltr">{item.contact_phone}</p><p>الحالة: {item.status === "open" ? "مفتوح" : "مغلق"}</p><button className="underline" onClick={() => closeOrOpen(item)}>{item.status === "open" ? "إغلاق الطلب" : "إعادة فتح الطلب"}</button><EditDonation item={item} onSaved={() => donations.refresh()} /></article>)}{donations.data && <PageNav data={donations.data} onPage={setPage} />}</section>;
}

function EditDonation({ item, onSaved }: { item: Donation; onSaved: () => void }) {
  const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const data = new FormData(event.currentTarget); setBusy(true); setMessage("");
    try { await updateDonation(item.id, { blood_group: String(data.get("blood_group")), hospital: String(data.get("hospital")), contact_phone: String(data.get("contact_phone")), description: String(data.get("description")) }); setMessage("تم تحديث الطلب."); onSaved(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث الطلب."); }
    finally { setBusy(false); }
  }
  return <details className="mt-3"><summary className="cursor-pointer underline">تعديل الطلب</summary><form onSubmit={submit} className="form-grid mt-2"><label>الفصيلة<select name="blood_group" defaultValue={item.blood_group} className="form-input">{["O+","O-","A+","A-","B+","B-","AB+","AB-"].map((group) => <option key={group}>{group}</option>)}</select></label><label>المستشفى<input required maxLength={150} name="hospital" defaultValue={item.hospital} className="form-input" /></label><label>هاتف التواصل<input required minLength={3} maxLength={20} name="contact_phone" defaultValue={item.contact_phone} className="form-input" /></label><label>الوصف<textarea required minLength={5} maxLength={2000} name="description" defaultValue={item.description} className="form-input" /></label><button disabled={busy} className="action">حفظ</button></form>{message && <Notice>{message}</Notice>}</details>;
}

function CreateDonation({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState(""); const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); const formElement = event.currentTarget; const form = new FormData(formElement); setBusy(true); setMessage("");
    try { await createDonation({ blood_group: String(form.get("blood_group")), hospital: String(form.get("hospital")), contact_phone: String(form.get("contact_phone")), description: String(form.get("description")) }); formElement.reset(); setMessage("تم نشر طلب التبرع."); onCreated(); }
    catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر إنشاء الطلب."); }
    finally { setBusy(false); }
  }
  return <details className="my-4"><summary className="cursor-pointer font-semibold">إضافة طلب تبرع</summary><form onSubmit={submit} className="form-grid mt-3"><label>الفصيلة<select name="blood_group" className="form-input">{["O+","O-","A+","A-","B+","B-","AB+","AB-"].map((group) => <option key={group}>{group}</option>)}</select></label><label>المستشفى<input required maxLength={150} name="hospital" className="form-input" /></label><label>هاتف التواصل<input required minLength={3} maxLength={20} name="contact_phone" className="form-input" /></label><label>الوصف<textarea required minLength={5} maxLength={2000} name="description" className="form-input" /></label><button className="action" disabled={busy}>نشر الطلب</button></form>{message && <Notice>{message}</Notice>}</details>;
}

function AuditView() {
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState({ user_id: "", action: "", entity_type: "", entity_id: "" });
  const query = new URLSearchParams(Object.entries(filters).filter(([, value]) => value));
  query.set("page", String(page));
  const audit = useLoad(() => getAuditLogs(`?${query}`), [query.toString()]);
  return <section><h2 className="page-title">سجل التدقيق</h2><div className="form-grid">{(["user_id", "action", "entity_type", "entity_id"] as const).map((key) => <label key={key}>{({ user_id: "رقم الموظف", action: "الإجراء", entity_type: "نوع السجل", entity_id: "رقم السجل" })[key]}<input className="form-input" inputMode={key.endsWith("id") ? "numeric" : undefined} value={filters[key]} onChange={(event) => { setFilters({ ...filters, [key]: event.target.value }); setPage(1); }} /></label>)}</div><Loading active={audit.loading} hasData={audit.data !== null} />{Boolean(audit.error) && <ErrorMessage error={audit.error} onRetry={audit.refresh} />}{audit.data?.items.length === 0 && <p>لا توجد سجلات تطابق التصفية.</p>}{audit.data?.items.map((entry) => <article className="list-row" key={entry.id}><p><strong>{entry.action}</strong> · {entry.entity_type} #{entry.entity_id} · الموظف #{entry.user_id}</p><time dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString("ar-LY")}</time></article>)}{audit.data && <PageNav data={audit.data} onPage={setPage} />}</section>;
}
