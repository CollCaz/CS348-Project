import { useEffect, useState, type FormEvent } from "react";
import {
  ApiRequestError, assignAmbulance, cancelAssignment, cancelReport,
  createAmbulance, createDonation, createUser, getAmbulances, getAssignments,
  getAuditLogs, getCandidates, getDashboard, getDonations, getNotifications, getReport,
  getReports, getRoute, getUsers, markNotificationRead, progressAssignment,
  resetUserPassword, reviewReport, setDuty, submitReport, trackReport,
  updateAmbulanceLocation, updateAmbulance, updateDonation, updateUser,
  type Ambulance, type Assignment, type Category, type Donation, type Priority,
  type Report, type StaffUser,
} from "./api";

const categories: Category[] = ["traffic_accident", "medical_emergency", "injury", "other"];
const priorities: Priority[] = ["low", "medium", "high", "critical"];
const statusLabels: Record<string, string> = {
  pending: "قيد المراجعة", reviewed: "تمت المراجعة", assigned: "تم الإسناد",
  en_route: "في الطريق", arrived: "وصلت الفرقة", completed: "مكتمل", cancelled: "ملغي",
};
const categoryLabels: Record<Category, string> = {
  traffic_accident: "حادث مروري", medical_emergency: "حالة طبية طارئة", injury: "إصابة", other: "أخرى",
};
const roleLabels = { admin: "مدير", officer: "موظف", paramedic: "مسعف" };
const priorityLabels: Record<Priority, string> = { low: "منخفضة", medium: "متوسطة", high: "عالية", critical: "حرجة" };

function Notice({ children }: { children: string }) {
  return <p role="status" className="my-4 rounded bg-slate-100 p-3 text-slate-800">{children}</p>;
}

function ErrorMessage({ error }: { error: unknown }) {
  return <div role="alert" className="my-3 text-red-800"><p>{error instanceof Error ? error.message : "تعذّر إكمال الطلب."}</p>{error instanceof ApiRequestError && error.fields && <ul className="list-disc pe-6">{Object.entries(error.fields).map(([field, message]) => <li key={field}>{field}: {message}</li>)}</ul>}{error instanceof ApiRequestError && error.status === 401 && <a className="font-semibold underline" href="/staff/login">انتهت الجلسة أو يلزم تسجيل الدخول</a>}</div>;
}

function PageNav({ data, onPage }: { data: { page: number; limit: number; total: number }; onPage: (page: number) => void }) {
  const pages = Math.max(1, Math.ceil(data.total / data.limit));
  if (pages < 2) return null;
  return <nav aria-label="صفحات النتائج" className="my-4 flex items-center gap-4"><button className="underline disabled:opacity-50" disabled={data.page <= 1} onClick={() => onPage(data.page - 1)}>السابق</button><span>صفحة {data.page} من {pages}</span><button className="underline disabled:opacity-50" disabled={data.page >= pages} onClick={() => onPage(data.page + 1)}>التالي</button></nav>;
}

function Loading({ active, hasData }: { active: boolean; hasData: boolean }) {
  return active && !hasData ? <p role="status" className="my-4">جارٍ تحميل البيانات…</p> : null;
}

function useLoad<T>(load: () => Promise<T>, dependencies: unknown[] = [], pollMs?: number) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [loading, setLoading] = useState(true);
  const [version, refresh] = useState(0);
  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);
    load().then((value) => active && setData(value)).catch((reason) => active && setError(reason)).finally(() => active && setLoading(false));
    return () => { active = false; };
  }, [...dependencies, version]);
  useEffect(() => {
    if (!pollMs) return;
    const timer = window.setInterval(() => refresh((value) => value + 1), pollMs);
    return () => window.clearInterval(timer);
  }, [pollMs]);
  return { data, error, loading, refresh: () => refresh((value) => value + 1) };
}

function SubmitReport() {
  const [receipt, setReceipt] = useState<{ reference: string } | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = new FormData(event.currentTarget);
    setBusy(true); setError(null);
    try {
      const result = await submitReport({
        contact_phone: String(form.get("contact_phone")),
        category: String(form.get("category")) as Category,
        description: String(form.get("description")),
        location: { latitude: Number(form.get("latitude")), longitude: Number(form.get("longitude")), source: "manual" },
      });
      setReceipt(result);
    } catch (reason) { setError(reason); }
    finally { setBusy(false); }
  }
  if (receipt) return <section><h2 className="text-xl font-bold">تم استلام البلاغ</h2><p>احتفظ برقم المرجع لمتابعة الحالة.</p><code dir="ltr" className="my-4 block break-all text-lg">{receipt.reference}</code><button className="action" onClick={async () => { try { await navigator.clipboard.writeText(receipt.reference); setCopied(true); } catch { setCopied(false); } }}>نسخ رقم المرجع</button>{copied && <p role="status">تم نسخ رقم المرجع.</p>}<button className="ms-4 underline" onClick={() => { setReceipt(null); setCopied(false); }}>تقديم بلاغ آخر</button></section>;
  return <form className="space-y-4" onSubmit={submit}>
    <label className="block">رقم الهاتف<input required name="contact_phone" minLength={3} maxLength={20} className="form-input" /></label>
    <label className="block">نوع البلاغ<select name="category" className="form-input">{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label>
    <label className="block">وصف الحالة<textarea required name="description" minLength={5} maxLength={2000} className="form-input" /></label>
    <fieldset className="space-y-3"><legend className="font-bold">موقع الحادث يدويًا</legend><p>إدخال الإحداثيات متاح. اختيار الموقع على الخريطة غير متاح بعد.</p>
      <label className="block">خط العرض<input required name="latitude" type="number" min="-90" max="90" step="any" className="form-input" /></label>
      <label className="block">خط الطول<input required name="longitude" type="number" min="-180" max="180" step="any" className="form-input" /></label>
    </fieldset>
    {Boolean(error) && <ErrorMessage error={error} />}
    <button disabled={busy} className="action">{busy ? "جارٍ الإرسال…" : "إرسال البلاغ التجريبي"}</button>
  </form>;
}

export function PublicReports() {
  const [reference, setReference] = useState("");
  const [tracking, setTracking] = useState<{ status: string; updated_at: string } | null>(null);
  const [trackingReference, setTrackingReference] = useState("");
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  async function track(event: FormEvent) {
    event.preventDefault(); setBusy(true); setError(null);
    try { setTracking(await trackReport(reference)); setTrackingReference(reference); } catch (reason) { setError(reason); setTracking(null); setTrackingReference(""); }
    finally { setBusy(false); }
  }
  useEffect(() => {
    if (!trackingReference) return;
    const timer = window.setInterval(() => {
      trackReport(trackingReference).then(setTracking).catch(setError);
    }, 10000);
    return () => window.clearInterval(timer);
  }, [trackingReference]);
  return <div className="space-y-10"><section><h2 className="page-title">تقديم بلاغ تجريبي</h2><p className="mb-4">هذا النموذج لا يرسل مساعدة فعلية. اتصل بخدمات الطوارئ المحلية عند الحاجة.</p><SubmitReport /></section>
    <section><h2 className="page-title">متابعة بلاغ</h2><form onSubmit={track} className="flex flex-wrap gap-3"><label>رقم المرجع<input required dir="ltr" className="form-input ms-2" value={reference} onChange={(event) => setReference(event.target.value)} /></label><button className="action" disabled={busy}>{busy ? "جارٍ البحث…" : "متابعة"}</button></form>
      {Boolean(error) && <ErrorMessage error={error} />}{tracking && <p className="mt-4" role="status">الحالة: {statusLabels[tracking.status] ?? tracking.status}</p>}</section></div>;
}

export function PublicInformation() {
  const [page, setPage] = useState(1);
  const donations = useLoad(() => getDonations(false, `?page=${page}`), [page]);
  return <div className="space-y-10"><section><h1 className="page-title">طلبات التبرع بالدم</h1><Loading active={donations.loading} hasData={donations.data !== null} />{Boolean(donations.error) && <ErrorMessage error={donations.error} />}{donations.data?.items.length === 0 && <p>لا توجد طلبات مفتوحة حاليًا.</p>}{donations.data?.items.map((item) => <article className="list-row" key={item.id}><h2 className="font-bold">{item.blood_group} — {item.hospital}</h2><p>{item.description}</p><p dir="ltr">{item.contact_phone}</p></article>)}{donations.data && <PageNav data={donations.data} onPage={setPage} />}</section>
    <section><h2 className="page-title">إرشادات أولية</h2><p>هذه معلومات عامة ولا تغني عن تقييم المختصين أو طلب المساعدة الطارئة.</p><ul className="list-disc space-y-2 pe-6"><li>عند النزيف الخارجي الشديد، اطلب المساعدة الطارئة واضغط مباشرة على الجرح بضماد نظيف إن أمكن، واستمر بالضغط.</li><li>للحروق الحرارية، أوقف التعرض للحرارة بأمان وبرّد الحرق بماء جارٍ بارد. لا تضع الثلج أو الزيوت أو معجون الأسنان على الحرق، واطلب الرعاية العاجلة للحروق العميقة أو الكبيرة.</li></ul><p className="mt-3">مصادر: <a className="underline" href="https://shop.redcross.org/take-a-class/resources/learn-first-aid/bleeding-life-threatening-external" target="_blank" rel="noreferrer">الصليب الأحمر الأمريكي: النزيف الشديد</a> · <a className="underline" href="https://www.who.int/news-room/fact-sheets/detail/burns/" target="_blank" rel="noreferrer">منظمة الصحة العالمية: الحروق</a></p></section>
    <section><h2 className="page-title">جهة الطوارئ</h2><p>مركز طب الطوارئ والدعم الليبي يعلن الرقم 1412 للحالات الطارئة.</p><p><a dir="ltr" className="text-xl font-bold underline" href="tel:1412">1412 — مركز طب الطوارئ والدعم</a></p><a className="underline" href="https://emsc.gov.ly/en/contact-us/" target="_blank" rel="noreferrer">المصدر الرسمي: مركز طب الطوارئ والدعم</a><p className="mt-2">هذا الموقع تجريبي ولا يتصل بالمركز.</p></section></div>;
}

export function StaffTools({ user }: { user: StaffUser }) {
  const [page, setPage] = useState(1);
  const notifications = useLoad(() => getNotifications(`?page=${page}`), [page], 15000);
  const [notice, setNotice] = useState("");
  async function mark(id: number) { try { await markNotificationRead(id); notifications.refresh(); } catch (e) { setNotice(e instanceof Error ? e.message : "تعذّر التحديث"); } }
  return <section><h2 className="page-title">الإشعارات</h2>{notice && <Notice>{notice}</Notice>}<Loading active={notifications.loading} hasData={notifications.data !== null} />{Boolean(notifications.error) && <ErrorMessage error={notifications.error} />}{notifications.data?.items.map((item) => <article className="list-row" key={item.id}><p>{item.message}</p><time>{new Date(item.created_at).toLocaleString("ar-LY")}</time>{!item.read_at && <button className="ms-4 underline" onClick={() => mark(item.id)}>تحديد كمقروء</button>}</article>)}{notifications.data && <PageNav data={notifications.data} onPage={setPage} />}<p className="mt-8">الدور الحالي: {roleLabels[user.role]}</p></section>;
}

export function OfficerReports() {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState("");
  const [category, setCategory] = useState("");
  const [priority, setPriority] = useState("");
  const query = new URLSearchParams();
  if (status) query.set("status", status);
  if (category) query.set("category", category);
  if (priority) query.set("priority", priority);
  query.set("page", String(page));
  const suffix = query.size ? `?${query.toString()}` : "";
  const reports = useLoad(() => getReports(suffix), [suffix], 15000);
  const [selected, setSelected] = useState<Report | null>(null);
  const [error, setError] = useState<unknown>(null);
  async function refresh() { reports.refresh(); if (selected) setSelected(await getReport(selected.id)); }
  return <section><h1 className="page-title">إدارة البلاغات</h1><div className="filter-row"><label>الحالة<select className="form-input" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1); }}><option value="">الكل</option>{Object.entries(statusLabels).map(([key,label]) => <option value={key} key={key}>{label}</option>)}</select></label><label>النوع<select className="form-input" value={category} onChange={(e) => { setCategory(e.target.value); setPage(1); }}><option value="">الكل</option>{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label><label>الأولوية<select className="form-input" value={priority} onChange={(e) => { setPriority(e.target.value); setPage(1); }}><option value="">الكل</option>{priorities.map((value) => <option key={value} value={value}>{priorityLabels[value]}</option>)}</select></label></div><Loading active={reports.loading} hasData={reports.data !== null} />{Boolean(reports.error) && <ErrorMessage error={reports.error} />}
    {reports.data?.items.length === 0 && <p>لا توجد بلاغات تطابق التصفية.</p>}
    {reports.data?.items.map((r) => <button key={r.id} className="list-row block w-full text-start" onClick={async () => { try { setSelected(await getReport(r.id)); setError(null); } catch (e) { setError(e); } }}><strong>#{r.id} · {categoryLabels[r.category]}</strong><span className="ms-4">{statusLabels[r.status]}</span>{r.priority && <span className="ms-4">{priorityLabels[r.priority]}</span>}</button>)}
    {Boolean(error) && <ErrorMessage error={error} />}{selected && <ReportReview report={selected} refresh={refresh} />}
    {reports.data && <PageNav data={reports.data} onPage={setPage} />}
  </section>;
}

function ReportReview({ report, refresh }: { report: Report; refresh: () => Promise<void> }) {
  const [category, setCategory] = useState(report.category); const [priority, setPriority] = useState<Priority>("medium"); const [candidates, setCandidates] = useState<Awaited<ReturnType<typeof getCandidates>> | null>(null); const [message,setMessage]=useState("");
  async function act(fn: () => Promise<unknown>) { try { await fn(); await refresh(); setMessage("تم تحديث البلاغ."); } catch (e) { setMessage(e instanceof Error ? e.message : "تعذّر التحديث."); } }
  return <article className="my-6 border-t pt-4"><h2 className="page-title">تفاصيل البلاغ #{report.id}</h2><p>{report.description}</p><p>الهاتف: <span dir="ltr">{report.contact_phone}</span></p><p>الحالة: {statusLabels[report.status]}</p><p>الموقع: {report.location?.latitude}, {report.location?.longitude}</p>
    {report.status==="pending" && <div className="my-4 flex flex-wrap gap-3"><select className="form-input" value={category} onChange={e=>setCategory(e.target.value as Category)}>{categories.map(c=><option key={c} value={c}>{categoryLabels[c]}</option>)}</select><select className="form-input" value={priority} onChange={e=>setPriority(e.target.value as Priority)}>{priorities.map(p=><option key={p} value={p}>{priorityLabels[p]}</option>)}</select><button className="action" onClick={()=>act(()=>reviewReport(report.id,category,priority))}>حفظ التقييم</button></div>}
    {report.status==="reviewed" && <button className="action my-3" onClick={()=>act(async()=>setCandidates(await getCandidates(report.id)))}>عرض المركبات المتاحة</button>}
    {candidates && <><p>طريقة الترتيب: {candidates.ranking_method==="distance"?"المسافة":"زمن الطريق"}</p>{candidates.candidates.length===0?<p>لا توجد مركبات متاحة.</p>:candidates.candidates.map(c=><div className="list-row" key={c.ambulance_id}>{c.unit_number} — {c.responder_name} — {(c.distance_meters/1000).toFixed(1)} كم {c.estimated_duration_seconds!==null&&` · ${Math.round(c.estimated_duration_seconds/60)} دقيقة`}<button className="ms-3 underline" onClick={()=>act(()=>assignAmbulance(report.id,c.ambulance_id))}>إسناد</button></div>)}</>}
    {report.active_assignment && ["assigned", "en_route"].includes(report.status) && <button className="mt-3 underline" onClick={() => act(() => cancelAssignment(report.active_assignment!.id))}>إلغاء الإسناد وإعادة البلاغ للمراجعة</button>}
    {["pending","reviewed","assigned"].includes(report.status)&&<button className="mt-3 text-red-800 underline" onClick={()=>act(()=>cancelReport(report.id))}>إلغاء البلاغ</button>}{report.history?.map((h,i)=><p key={i}>{statusLabels[h.status]} — {new Date(h.created_at).toLocaleString("ar-LY")}</p>)}{message&&<Notice>{message}</Notice>}
  </article>;
}

export function ParamedicTools({ user }: { user: StaffUser }) {
  const [page, setPage] = useState(1);
  const assignments = useLoad(() => getAssignments(`?page=${page}`), [page], 15000);
  const [error,setError]=useState("");
  const [duty,setDutyValue]=useState(user.responder?.duty_status??"off_duty");
  async function progress(a:Assignment,status:"en_route"|"arrived"|"completed"){try{await progressAssignment(a.id,status);assignments.refresh()}catch(e){setError(e instanceof Error?e.message:"تعذّر تحديث المهمة.")}}
  return <section><h1 className="page-title">مهامي</h1><label>حالة المناوبة<select className="form-input ms-2" value={duty} onChange={async e=>{const value=e.target.value as "on_duty"|"off_duty";try{await setDuty(value);setDutyValue(value)}catch(err){setError(err instanceof Error?err.message:"تعذّر التحديث.")}}}><option value="off_duty">خارج المناوبة</option><option value="on_duty">في المناوبة</option></select></label>{user.responder?.ambulance && <LocationUpdate ambulance={user.responder.ambulance} />}{error&&<p role="alert">{error}</p>}<Loading active={assignments.loading} hasData={assignments.data !== null} />{Boolean(assignments.error)&&<ErrorMessage error={assignments.error}/>}
    {assignments.data?.items.length === 0 && <p>لا توجد مهام مسندة.</p>}{assignments.data?.items.map(a=><AssignmentRow key={a.id} assignment={a} progress={progress} />)}{assignments.data && <PageNav data={assignments.data} onPage={setPage} />}</section>;
}
function AssignmentRow({assignment:a,progress}:{assignment:Assignment;progress:(a:Assignment,s:"en_route"|"arrived"|"completed")=>void}) {
 const [route,setRoute]=useState<Awaited<ReturnType<typeof getRoute>>|null>(null); const [error,setError]=useState(""); const [report,setReport]=useState<Report|null>(null);
 const next=a.report_status==="assigned"?"en_route":a.report_status==="en_route"?"arrived":a.report_status==="arrived"?"completed":null;
 return <article className="list-row"><h2 className="font-bold">{a.unit_number} · البلاغ #{a.report_id}</h2><p>الحالة: {statusLabels[a.report_status]}</p>{a.status === "active" && <><button className="underline" onClick={async()=>{try{setRoute(await getRoute(a.id));setError("")}catch(e){setError(e instanceof Error?e.message:"تعذّر تحميل المسار.")}}}>عرض المسار</button><button className="ms-4 underline" onClick={async()=>{try{setReport(await getReport(a.report_id));setError("")}catch(e){setError(e instanceof Error?e.message:"تعذّر تحميل تفاصيل البلاغ.")}}}>تفاصيل البلاغ</button></>}{route&&<div className="mt-3"><p>{route.available?"المسار متاح":"المسار غير متاح"}</p>{route.distance_meters!==null&&<p>المسافة التقريبية: {(route.distance_meters/1000).toFixed(1)} كم</p>}{route.estimated_duration_seconds!==null&&<p>الوقت التقريبي: {Math.round(route.estimated_duration_seconds/60)} دقيقة</p>}{route.reason&&<p>{route.reason}</p>}<p>موقع الانطلاق: {route.origin.latitude}, {route.origin.longitude}</p><p>موقع البلاغ: {route.destination.latitude}, {route.destination.longitude}</p><p>الموقع هو آخر إحداثيات سجلها النظام؛ لا يتوفر وقت آخر تحديث ضمن استجابة المسار.</p></div>}{report&&<div className="mt-3 border-t pt-3"><p>{report.description}</p><p>هاتف التواصل: <span dir="ltr">{report.contact_phone}</span></p><p>العنوان: {report.location?.address??"غير محدد"}</p></div>}{error&&<p role="alert">{error}</p>}{next&&<button className="action mt-3" onClick={()=>progress(a,next)}>{next==="en_route"?"قبول والانطلاق":next==="arrived"?"تسجيل الوصول":"إكمال المهمة"}</button>}</article>;
}

function LocationUpdate({ ambulance, onUpdated }: { ambulance: { id: number; unit_number: string }; onUpdated?: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    setBusy(true); setMessage("");
    try {
      await updateAmbulanceLocation(ambulance.id, Number(form.get("latitude")), Number(form.get("longitude")));
      setMessage("تم تحديث موقع المركبة.");
      formElement.reset();
      onUpdated?.();
    } catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث الموقع."); }
    finally { setBusy(false); }
  }
  return <details className="my-5"><summary className="cursor-pointer font-semibold">تحديث موقع {ambulance.unit_number} بالإحداثيات</summary><p className="my-2">أدخل الإحداثيات يدويًا. تحديث GPS والخريطة غير متاح في هذه الواجهة.</p><form onSubmit={submit} className="form-grid"><label>خط العرض<input required type="number" min="-90" max="90" step="any" name="latitude" className="form-input" /></label><label>خط الطول<input required type="number" min="-180" max="180" step="any" name="longitude" className="form-input" /></label><button disabled={busy} className="action">حفظ الموقع</button></form>{message&&<Notice>{message}</Notice>}</details>;
}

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
      <a className="tab" href="/staff/reports">البلاغات والإسناد</a>
    </nav>
    {view === "overview" && <section><h2 className="page-title">مؤشرات التشغيل</h2><Loading active={dashboard.loading} hasData={dashboard.data !== null} />{Boolean(dashboard.error) && <ErrorMessage error={dashboard.error} />}{dashboard.data && <><div className="metric-grid">{Object.entries(dashboard.data.reports).map(([key, value]) => <article className="metric" key={key}><span>{statusLabels[key] ?? key}</span><strong>{value}</strong></article>)}</div><h3 className="mt-6 font-bold">الأسطول</h3><div className="metric-grid">{Object.entries(dashboard.data.fleet).map(([key, value]) => <article className="metric" key={key}><span>{fleetLabels[key] ?? key}</span><strong>{value}</strong></article>)}</div></>}</section>}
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

function StaffManagement() {
  const [page, setPage] = useState(1);
  const users = useLoad(() => getUsers(`?page=${page}`), [page], 15000);
  const ambulances = useLoad(() => getAmbulances());
  const [notice, setNotice] = useState("");
  async function change(id: number, patch: Record<string, unknown>) {
    try { await updateUser(id, patch); users.refresh(); setNotice("تم تحديث الحساب."); }
    catch (error) { setNotice(error instanceof Error ? error.message : "تعذّر تحديث الحساب."); }
  }
  return <section><h2 className="page-title">حسابات الموظفين والتخصيص</h2>
    {notice && <Notice>{notice}</Notice>}<Loading active={users.loading} hasData={users.data !== null} />{Boolean(users.error) && <ErrorMessage error={users.error} />}<Loading active={ambulances.loading} hasData={ambulances.data !== null} />{Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} />}
    <CreateStaff onCreated={() => users.refresh()} />
    <div className="divide-y divide-slate-200">{users.data?.items.map((person) => <article className="list-row" key={person.id}>
      <h3 className="font-bold">{person.name} · {roleLabels[person.role]}</h3><p dir="ltr">{person.email} · {person.phone}</p>
      <label className="inline-flex items-center gap-2"><input type="checkbox" checked={person.is_active} onChange={(event) => change(person.id, { is_active: event.target.checked })} />حساب نشط</label>
      {person.role === "paramedic" && <label className="ms-5">المركبة<select className="form-input ms-2" value={person.responder?.ambulance?.id ?? ""} onChange={(event) => change(person.id, { ambulance_id: event.target.value ? Number(event.target.value) : null })}><option value="">بدون تخصيص</option>{ambulances.data?.items.map((vehicle) => <option key={vehicle.id} value={vehicle.id}>{vehicle.unit_number} {vehicle.available ? "(متاحة)" : "(مشغولة أو غير متاحة)"}</option>)}</select></label>}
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
  return <section><h2 className="page-title">إدارة الأسطول</h2>{message && <Notice>{message}</Notice>}<Loading active={ambulances.loading} hasData={ambulances.data !== null} />{Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} />}<CreateAmbulance onCreated={() => ambulances.refresh()} />
    {ambulances.data?.items.length === 0 && <p>لا توجد مركبات مسجلة.</p>}{ambulances.data?.items.map((vehicle) => <article className="list-row" key={vehicle.id}><h3 className="font-bold">{vehicle.unit_number} · {vehicle.plate_number}</h3><p>الحالة التشغيلية: {vehicle.operational_status === "operational" ? "صالحة للعمل" : "خارج الخدمة"} · {vehicle.available ? "متاحة" : vehicle.reason ?? "غير متاحة"}</p><p>المسعف: {vehicle.responder_name ?? "غير مخصص"}</p>{vehicle.latitude !== null && vehicle.longitude !== null && <p>آخر موقع مسجل: {vehicle.latitude}, {vehicle.longitude}{vehicle.location_updated_at && <> · <time dateTime={vehicle.location_updated_at}>{new Date(vehicle.location_updated_at).toLocaleString("ar-LY")}</time></>}</p>}<label>الحالة<select className="form-input ms-2" value={vehicle.operational_status} onChange={(event) => status(vehicle, event.target.value as Ambulance["operational_status"])}><option value="operational">صالحة للعمل</option><option value="out_of_service">خارج الخدمة</option></select></label><EditAmbulance vehicle={vehicle} onSaved={() => ambulances.refresh()} /><LocationUpdate ambulance={vehicle} onUpdated={() => ambulances.refresh()} /></article>)}{ambulances.data && <PageNav data={ambulances.data} onPage={setPage} />}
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
  return <section><h2 className="page-title">طلبات التبرع بالدم</h2>{message && <Notice>{message}</Notice>}<Loading active={donations.loading} hasData={donations.data !== null} />{Boolean(donations.error) && <ErrorMessage error={donations.error} />}<CreateDonation onCreated={() => donations.refresh()} />{donations.data?.items.length === 0 && <p>لا توجد طلبات مسجلة.</p>}{donations.data?.items.map((item) => <article className="list-row" key={item.id}><h3 className="font-bold">{item.blood_group} · {item.hospital}</h3><p>{item.description}</p><p dir="ltr">{item.contact_phone}</p><p>الحالة: {item.status === "open" ? "مفتوح" : "مغلق"}</p><button className="underline" onClick={() => closeOrOpen(item)}>{item.status === "open" ? "إغلاق الطلب" : "إعادة فتح الطلب"}</button><EditDonation item={item} onSaved={() => donations.refresh()} /></article>)}{donations.data && <PageNav data={donations.data} onPage={setPage} />}</section>;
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
  return <section><h2 className="page-title">سجل التدقيق</h2><div className="form-grid">{(["user_id", "action", "entity_type", "entity_id"] as const).map((key) => <label key={key}>{({ user_id: "رقم الموظف", action: "الإجراء", entity_type: "نوع السجل", entity_id: "رقم السجل" })[key]}<input className="form-input" inputMode={key.endsWith("id") ? "numeric" : undefined} value={filters[key]} onChange={(event) => { setFilters({ ...filters, [key]: event.target.value }); setPage(1); }} /></label>)}</div><Loading active={audit.loading} hasData={audit.data !== null} />{Boolean(audit.error) && <ErrorMessage error={audit.error} />}{audit.data?.items.map((entry) => <article className="list-row" key={entry.id}><p><strong>{entry.action}</strong> · {entry.entity_type} #{entry.entity_id} · الموظف #{entry.user_id}</p><time dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString("ar-LY")}</time></article>)}{audit.data && <PageNav data={audit.data} onPage={setPage} />}</section>;
}
