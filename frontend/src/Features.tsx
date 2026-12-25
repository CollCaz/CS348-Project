import * as L from "leaflet";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link } from "react-router";
import "leaflet/dist/leaflet.css";
import {
  ApiRequestError, assignAmbulance, cancelAssignment, cancelReport,
  createAmbulance, createDonation, createUser, getAmbulances, getAssignments,
  getAuditLogs, getCandidates, getCurrentUser, getDashboard, getDonations, getNotifications, getReport,
  getReports, getRoute, getUsers, markNotificationRead, progressAssignment,
  resetUserPassword, reviewReport, setDuty, submitReport, trackReport,
  updateAmbulanceLocation, updateAmbulance, updateDonation, updateReport, updateUser,
  type Ambulance, type Assignment, type Category, type Donation, type Priority,
  type Report, type ReportUpdate, type StaffUser,
  type RouteResult,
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
const notificationLabels: Record<string, string> = {
  "New report": "بلاغ جديد",
  "New assignment": "مهمة إسعاف جديدة",
  "Assignment cancelled": "تم إلغاء الإسناد",
};
const statusTones: Record<string, string> = {
  pending: "bg-amber-100 text-amber-900",
  reviewed: "bg-sky-100 text-sky-900",
  assigned: "bg-indigo-100 text-indigo-900",
  en_route: "bg-blue-100 text-blue-900",
  arrived: "bg-teal-100 text-teal-900",
  completed: "bg-emerald-100 text-emerald-900",
  cancelled: "bg-slate-200 text-slate-800",
};
const priorityTones: Record<Priority, string> = {
  low: "bg-slate-100 text-slate-800",
  medium: "bg-amber-100 text-amber-900",
  high: "bg-orange-100 text-orange-900",
  critical: "bg-red-100 text-red-900",
};

function StatusBadge({ status }: { status: string }) {
  return <span className={`badge ${statusTones[status] ?? "bg-slate-100 text-slate-800"}`}>{statusLabels[status] ?? status}</span>;
}

function PriorityBadge({ priority }: { priority: Priority }) {
  return <span className={`badge ${priorityTones[priority]}`}>{priorityLabels[priority]}</span>;
}

function Notice({ children }: { children: string }) {
  return <p role="status" className="my-4 rounded bg-slate-100 p-3 text-slate-800">{children}</p>;
}

function ErrorMessage({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  return <div role="alert" className="my-3 text-red-800"><p>{error instanceof Error ? error.message : "تعذّر إكمال الطلب."}</p>{error instanceof ApiRequestError && error.status === 401 && <Link className="font-semibold underline" to="/staff/login">انتهت الجلسة أو يلزم تسجيل الدخول</Link>}{onRetry && <button type="button" className="mt-2 rounded border border-red-800 px-3 py-1 font-semibold underline" onClick={onRetry}>إعادة المحاولة</button>}</div>;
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

type CoordinateInput = { latitude: string; longitude: string };

// Reports a failure only while no tile has loaded, so one missing tile does not hide a usable map.
function addTiles(map: L.Map, onFailure: (failed: boolean) => void) {
  let loaded = false;
  L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
  })
    .on("tileload", () => { loaded = true; onFailure(false); })
    .on("tileerror", () => { if (!loaded) onFailure(true); })
    .addTo(map);
}

function TilesFailed() {
  return <p role="status" className="my-2 rounded bg-amber-50 p-3 text-amber-950">تعذّر تحميل الخريطة. اعتمد على الإحداثيات المكتوبة في هذه الصفحة.</p>;
}

function IncidentMap({ coordinates, onChange }: { coordinates: CoordinateInput; onChange: (value: CoordinateInput) => void }) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  const map = useRef<L.Map | null>(null);
  const marker = useRef<L.Marker | null>(null);
  const change = useRef(onChange);

  useEffect(() => { change.current = onChange; }, [onChange]);
  useEffect(() => {
    if (!element.current) return;
    const instance = L.map(element.current, { scrollWheelZoom: false }).setView([32.8872, 13.1913], 12);
    addTiles(instance, setTilesFailed);
    instance.on("click", ({ latlng }: L.LeafletMouseEvent) => {
      change.current({ latitude: latlng.lat.toFixed(6), longitude: latlng.lng.toFixed(6) });
    });
    map.current = instance;
    return () => {
      instance.remove();
      map.current = null;
      marker.current = null;
    };
  }, []);

  useEffect(() => {
    const instance = map.current;
    const latitude = Number(coordinates.latitude);
    const longitude = Number(coordinates.longitude);
    const valid = coordinates.latitude !== "" && coordinates.longitude !== "" &&
      Number.isFinite(latitude) && Number.isFinite(longitude) && Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180;
    if (!instance || !valid) {
      marker.current?.remove();
      marker.current = null;
      return;
    }
    const point: L.LatLngExpression = [latitude, longitude];
    if (marker.current) marker.current.setLatLng(point);
    else {
      const icon = L.divIcon({ className: "incident-marker", html: "", iconSize: [20, 20], iconAnchor: [10, 10] });
      marker.current = L.marker(point, { icon, draggable: true, autoPan: true }).addTo(instance);
      marker.current.on("dragend", () => {
        const selected = marker.current?.getLatLng();
        if (selected) change.current({ latitude: selected.lat.toFixed(6), longitude: selected.lng.toFixed(6) });
      });
    }
    instance.panTo(point);
  }, [coordinates.latitude, coordinates.longitude]);

  return <>{tilesFailed && <TilesFailed />}<div ref={element} aria-label="خريطة اختيار موقع الحادث" className="incident-map" /></>;
}

function ReportLocationMap({ latitude, longitude }: { latitude: number; longitude: number }) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  useEffect(() => {
    if (!element.current) return;
    const instance = L.map(element.current, { scrollWheelZoom: false }).setView([latitude, longitude], 14);
    addTiles(instance, setTilesFailed);
    L.circleMarker([latitude, longitude], { radius: 9, color: "#b91c1c", fillOpacity: 1 })
      .bindTooltip("موقع البلاغ").addTo(instance);
    return () => { instance.remove(); };
  }, [latitude, longitude]);
  return <>{tilesFailed && <TilesFailed />}<div ref={element} aria-label="خريطة موقع البلاغ" className="incident-map my-3" /></>;
}

function SubmitReport({ onTrackReference }: { onTrackReference?: (reference: string) => void }) {
  const [receipt, setReceipt] = useState<{ reference: string } | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);
  const [copyMessage, setCopyMessage] = useState("");
  const [coordinates, setCoordinates] = useState<CoordinateInput>({ latitude: "", longitude: "" });
  const [locationSource, setLocationSource] = useState<"gps" | "manual">("manual");
  const [accuracy, setAccuracy] = useState<number | undefined>();
  const [locationError, setLocationError] = useState("");
  const [locating, setLocating] = useState(false);
  function setManualCoordinates(value: CoordinateInput) {
    setCoordinates(value);
    setLocationSource("manual");
    setAccuracy(undefined);
    setLocationError("");
  }
  function locateMe() {
    setLocationError("");
    if (!navigator.geolocation) {
      setLocationError("هذا المتصفح لا يوفر تحديد الموقع. أدخل الإحداثيات أو اختر الموقع على الخريطة.");
      return;
    }
    setLocating(true);
    navigator.geolocation.getCurrentPosition(
      ({ coords: position }) => {
        setCoordinates({ latitude: position.latitude.toFixed(6), longitude: position.longitude.toFixed(6) });
        setLocationSource("gps");
        setAccuracy(position.accuracy);
        setLocationError("");
        setLocating(false);
      },
      (reason) => {
        const message = reason.code === reason.PERMISSION_DENIED
          ? "لم يُسمح باستخدام الموقع. فعّل الإذن أو أدخل الإحداثيات يدويًا."
          : reason.code === reason.POSITION_UNAVAILABLE
            ? "تعذّر تحديد الموقع الحالي. اختر نقطة على الخريطة أو أدخل الإحداثيات."
            : "انتهت مهلة تحديد الموقع. حاول مجددًا أو أدخل الإحداثيات يدويًا.";
        setLocationError(message);
        setLocating(false);
      },
      { enableHighAccuracy: true, timeout: 10000, maximumAge: 0 },
    );
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = new FormData(event.currentTarget);
    const address = String(form.get("address") ?? "").trim();
    setBusy(true); setError(null);
    try {
      const result = await submitReport({
        contact_phone: String(form.get("contact_phone")),
        category: String(form.get("category")) as Category,
        description: String(form.get("description")),
        location: {
          latitude: Number(coordinates.latitude),
          longitude: Number(coordinates.longitude),
          source: locationSource,
          ...(accuracy === undefined ? {} : { accuracy }),
          ...(address ? { address } : {}),
        },
      });
      setReceipt(result);
    } catch (reason) { setError(reason); }
    finally { setBusy(false); }
  }
  async function copyReference() {
    try {
      if (!navigator.clipboard?.writeText) throw new Error("clipboard unavailable");
      await navigator.clipboard.writeText(receipt?.reference ?? "");
      setCopied(true);
      setCopyMessage("تم نسخ رقم المرجع.");
    } catch {
      setCopied(false);
      setCopyMessage("تعذر النسخ التلقائي. حدد رقم المرجع وانسخه يدويًا.");
    }
  }
  if (receipt) return <section className="card border-teal-200 bg-teal-50"><h2 className="text-xl font-bold text-teal-900">تم استلام البلاغ</h2><p className="mt-1">احتفظ برقم المرجع لمتابعة الحالة.</p><code dir="ltr" className="my-4 block break-all rounded-lg border border-teal-200 bg-white p-3 text-center text-lg font-bold">{receipt.reference}</code><div className="flex flex-wrap gap-3"><button type="button" className="action" onClick={copyReference}>نسخ رقم المرجع</button>{onTrackReference && <button type="button" className="secondary-action" onClick={() => onTrackReference(receipt.reference)}>متابعة هذا البلاغ</button>}<button type="button" className="secondary-action" onClick={() => { setReceipt(null); setCopied(false); setCopyMessage(""); setCoordinates({ latitude: "", longitude: "" }); setLocationSource("manual"); setAccuracy(undefined); setLocationError(""); }}>تقديم بلاغ آخر</button></div>{copyMessage && <p role="status" className={`mt-3 font-semibold ${copied ? "text-teal-800" : "text-red-800"}`}>{copyMessage}</p>}</section>;
  return <form className="space-y-4" onSubmit={submit}>
    <label className="block">رقم الهاتف<input required name="contact_phone" minLength={3} maxLength={20} className="form-input" /></label>
    <label className="block">نوع البلاغ<select name="category" className="form-input">{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label>
    <label className="block">وصف الحالة<textarea required name="description" minLength={5} maxLength={2000} className="form-input" /></label>
    <fieldset className="space-y-3"><legend className="font-bold">موقع الحادث</legend><p>اختر نقطة على الخريطة أو أدخل الإحداثيات. يمكنك أيضًا استخدام موقع الجهاز.</p>
      <IncidentMap coordinates={coordinates} onChange={setManualCoordinates} />
      <p className="text-sm text-slate-600">© مساهمو OpenStreetMap. إذا تعذّر تحميل الخريطة، أدخل الإحداثيات أدناه.</p>
      <button type="button" className="rounded border border-slate-400 px-3 py-2 underline disabled:opacity-60" disabled={locating} onClick={locateMe}>{locating ? "جارٍ تحديد الموقع…" : "استخدام موقعي الحالي"}</button>
      {locationSource === "gps" && accuracy !== undefined && <p role="status">مصدر الموقع GPS · دقة تقريبية {Math.round(accuracy)} متر</p>}
      {locationError && <p role="alert">{locationError}</p>}
      <label className="block">خط العرض<input required name="latitude" type="number" min="-90" max="90" step="any" value={coordinates.latitude} onChange={(event) => setManualCoordinates({ ...coordinates, latitude: event.target.value })} className="form-input" /></label>
      <label className="block">خط الطول<input required name="longitude" type="number" min="-180" max="180" step="any" value={coordinates.longitude} onChange={(event) => setManualCoordinates({ ...coordinates, longitude: event.target.value })} className="form-input" /></label>
      <label className="block">وصف العنوان (اختياري)<input name="address" maxLength={300} className="form-input" placeholder="مثال: قرب تقاطع ..." /></label>
      <p>مصدر الإحداثيات المسجلة: {locationSource === "gps" ? "GPS" : "يدوي"}</p>
    </fieldset>
    {Boolean(error) && <ErrorMessage error={error} />}
    <button disabled={busy} className="action">{busy ? "جارٍ الإرسال…" : "إرسال البلاغ التجريبي"}</button>
  </form>;
}

export function PublicReports() {
  const [reference, setReference] = useState("");
  const [tracking, setTracking] = useState<{ status: string; created_at: string; updated_at: string } | null>(null);
  const [trackingReference, setTrackingReference] = useState("");
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  async function lookupReference(value: string) {
    const cleanReference = value.trim();
    if (!cleanReference) { setError(new Error("أدخل رقم المرجع.")); return; }
    setBusy(true); setError(null);
    try { setTracking(await trackReport(cleanReference)); setReference(cleanReference); setTrackingReference(cleanReference); } catch (reason) { setError(reason); setTracking(null); setTrackingReference(""); }
    finally { setBusy(false); }
  }
  async function track(event: FormEvent) {
    event.preventDefault();
    await lookupReference(reference);
  }
  useEffect(() => {
    if (!trackingReference || tracking?.status === "completed" || tracking?.status === "cancelled") return;
    const timer = window.setInterval(() => {
      trackReport(trackingReference).then(setTracking).catch(setError);
    }, 10000);
    return () => window.clearInterval(timer);
  }, [trackingReference, tracking?.status]);
  return <div className="space-y-8"><section className="card"><h1 className="page-title">تقديم بلاغ تجريبي</h1><p className="mb-4 text-slate-700">هذا النموذج لا يرسل مساعدة فعلية. في الحالات الطارئة الحقيقية <a className="font-bold underline" href="tel:1412">اتصل بمركز طب الطوارئ والدعم: <span dir="ltr">1412</span></a>.</p><SubmitReport onTrackReference={(value) => { void lookupReference(value); }} /></section>
    <section className="card"><h2 className="page-title">متابعة بلاغ</h2><form onSubmit={track} className="flex flex-wrap items-end gap-3"><label className="w-full max-w-md">رقم المرجع<input required dir="ltr" className="form-input" value={reference} onChange={(event) => setReference(event.target.value)} /></label><button className="action" disabled={busy}>{busy ? "جارٍ البحث…" : "متابعة"}</button></form>
      {Boolean(error) && <ErrorMessage error={error} />}{tracking && <div className="mt-4 space-y-1 rounded-lg bg-slate-50 p-4" role="status"><p className="flex items-center gap-2">الحالة: <StatusBadge status={tracking.status} /></p><p>تاريخ الإنشاء: <time dateTime={tracking.created_at}>{new Date(tracking.created_at).toLocaleString("ar-LY")}</time></p><p>آخر تحديث: <time dateTime={tracking.updated_at}>{new Date(tracking.updated_at).toLocaleString("ar-LY")}</time></p></div>}</section></div>;
}

export function PublicInformation() {
  const [page, setPage] = useState(1);
  const donations = useLoad(() => getDonations(false, `?page=${page}`), [page]);
  return <div className="space-y-10"><section><h1 className="page-title">طلبات التبرع بالدم</h1><Loading active={donations.loading} hasData={donations.data !== null} />{Boolean(donations.error) && <ErrorMessage error={donations.error} onRetry={donations.refresh} />}{donations.data?.items.length === 0 && <p>لا توجد طلبات مفتوحة حاليًا.</p>}{donations.data?.items.map((item) => <article className="list-row" key={item.id}><h2 className="font-bold">{item.blood_group} — {item.hospital}</h2><p>{item.description}</p><p dir="ltr">{item.contact_phone}</p></article>)}{donations.data && <PageNav data={donations.data} onPage={setPage} />}</section>
    <section><h2 className="page-title">إرشادات أولية</h2><p>هذه معلومات عامة ولا تغني عن تقييم المختصين أو طلب المساعدة الطارئة. في ليبيا، اتصل بمركز طب الطوارئ والدعم على 1412 عند الحاجة العاجلة.</p><ul className="list-disc space-y-2 pe-6"><li>عند النزيف الخارجي الشديد، اطلب المساعدة عبر 1412 واضغط مباشرة على الجرح بضماد نظيف إن أمكن، واستمر بالضغط.</li><li>للحروق الحرارية، أوقف التعرض للحرارة بأمان وبرّد الحرق بماء جارٍ بارد. أبق بقية الجسم دافئًا. لا تضع الثلج أو الزيوت أو معجون الأسنان على الحرق، واطلب الرعاية العاجلة للحروق العميقة أو الكبيرة.</li></ul><p className="mt-3">مصادر: <a className="underline" href="https://www.redcross.org/take-a-class/resources/learn-first-aid/bleeding-life-threatening-external" target="_blank" rel="noreferrer">الصليب الأحمر الأمريكي: النزيف الخارجي الشديد</a> · <a className="underline" href="https://www.who.int/news-room/fact-sheets/detail/burns/" target="_blank" rel="noreferrer">منظمة الصحة العالمية: الحروق</a> · <a className="underline" href="https://emsc.gov.ly/en/contact-us/" target="_blank" rel="noreferrer">مركز طب الطوارئ والدعم: رقم 1412</a></p></section>
    <section><h2 className="page-title">جهة الطوارئ</h2><p>مركز طب الطوارئ والدعم الليبي يعلن الرقم 1412 للحالات الطارئة.</p><p><a dir="ltr" className="text-xl font-bold underline" href="tel:1412">1412 — مركز طب الطوارئ والدعم</a></p><a className="underline" href="https://emsc.gov.ly/en/contact-us/" target="_blank" rel="noreferrer">المصدر الرسمي: مركز طب الطوارئ والدعم</a><p className="mt-2">هذا الموقع تجريبي ولا يتصل بالمركز.</p></section></div>;
}

export function StaffTools({ user }: { user: StaffUser }) {
  const [page, setPage] = useState(1);
  const [unreadOnly, setUnreadOnly] = useState(false);
  const query = new URLSearchParams({ page: String(page) });
  if (unreadOnly) query.set("unread", "true");
  const notifications = useLoad(() => getNotifications(`?${query}`), [query.toString()], 15000);
  const [notice, setNotice] = useState("");
  async function mark(id: number) { try { await markNotificationRead(id); notifications.refresh(); } catch (e) { setNotice(e instanceof Error ? e.message : "تعذّر التحديث"); } }
  return <section><h1 className="page-title">الإشعارات</h1><label className="mb-4 inline-flex items-center gap-2"><input type="checkbox" checked={unreadOnly} onChange={(event) => { setUnreadOnly(event.target.checked); setPage(1); }} />غير المقروءة فقط</label>{notice && <Notice>{notice}</Notice>}<Loading active={notifications.loading} hasData={notifications.data !== null} />{Boolean(notifications.error) && <ErrorMessage error={notifications.error} onRetry={notifications.refresh} />}{notifications.data?.items.map((item) => <article className={`list-row flex flex-wrap items-center justify-between gap-3 ${!item.read_at ? "border-teal-300 bg-teal-50/40" : ""}`} key={item.id}><div><p className="font-semibold">{notificationLabels[item.message] ?? item.message}</p><time className="text-sm text-slate-600" dateTime={item.created_at}>{new Date(item.created_at).toLocaleString("ar-LY")}</time></div>{!item.read_at && <button className="secondary-action" onClick={() => mark(item.id)}>تحديد كمقروء</button>}</article>)}{notifications.data?.items.length === 0 && <p>لا توجد إشعارات.</p>}{notifications.data && <PageNav data={notifications.data} onPage={setPage} />}<p className="mt-8 text-sm text-slate-600">الدور الحالي: {roleLabels[user.role]}</p></section>;
}

export function OfficerReports({ user }: { user: StaffUser }) {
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
  return <section><h1 className="page-title">إدارة البلاغات</h1><div className="filter-row"><label>الحالة<select className="form-input" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1); }}><option value="">الكل</option>{Object.entries(statusLabels).map(([key,label]) => <option value={key} key={key}>{label}</option>)}</select></label><label>النوع<select className="form-input" value={category} onChange={(e) => { setCategory(e.target.value); setPage(1); }}><option value="">الكل</option>{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label><label>الأولوية<select className="form-input" value={priority} onChange={(e) => { setPriority(e.target.value); setPage(1); }}><option value="">الكل</option>{priorities.map((value) => <option key={value} value={value}>{priorityLabels[value]}</option>)}</select></label></div><Loading active={reports.loading} hasData={reports.data !== null} />{Boolean(reports.error) && <ErrorMessage error={reports.error} onRetry={reports.refresh} />}
    {reports.data?.items.length === 0 && <p>لا توجد بلاغات تطابق التصفية.</p>}
    {reports.data?.items.map((r) => <button key={r.id} className={`list-row flex w-full cursor-pointer flex-wrap items-center gap-3 text-start hover:border-teal-600 ${selected?.id === r.id ? "border-teal-700 bg-teal-50/50" : ""}`} onClick={async () => { try { setSelected(await getReport(r.id)); setError(null); } catch (e) { setError(e); } }}><strong>#{r.id} · {categoryLabels[r.category]}</strong><StatusBadge status={r.status} />{r.priority && <PriorityBadge priority={r.priority} />}</button>)}
    {Boolean(error) && <ErrorMessage error={error} />}{selected && <ReportReview report={selected} canEdit={user.role === "admin"} refresh={refresh} />}
    {reports.data && <PageNav data={reports.data} onPage={setPage} />}
  </section>;
}

function EditReport({ report, busy, onSave }: { report: Report; busy: boolean; onSave: (input: ReportUpdate) => void }) {
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const text = (name: string) => String(form.get(name)).trim();
    // Send only what changed, so an untouched GPS location keeps its source and accuracy.
    const input: ReportUpdate = {};
    if (text("contact_phone") !== report.contact_phone) input.contact_phone = text("contact_phone");
    if (text("description") !== report.description) input.description = text("description");
    if (text("category") !== report.category) input.category = text("category") as Category;
    if (report.priority && text("priority") !== report.priority) input.priority = text("priority") as Priority;
    if (report.location) {
      const latitude = Number(text("latitude"));
      const longitude = Number(text("longitude"));
      const address = text("address") || null;
      const moved = latitude !== report.location.latitude || longitude !== report.location.longitude;
      if (moved) input.location = { latitude, longitude, source: "manual", accuracy: null, address };
      else if (address !== (report.location.address ?? null)) input.location = { ...report.location, address };
    }
    onSave(input);
  }
  return <details className="my-4"><summary className="cursor-pointer underline">تعديل بيانات البلاغ</summary><form onSubmit={submit} className="form-grid mt-2">
    <label>رقم الهاتف<input required minLength={3} maxLength={20} name="contact_phone" defaultValue={report.contact_phone} dir="ltr" className="form-input" /></label>
    <label>نوع البلاغ<select name="category" defaultValue={report.category} className="form-input">{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label>
    {report.priority && <label>الأولوية<select name="priority" defaultValue={report.priority} className="form-input">{priorities.map((value) => <option key={value} value={value}>{priorityLabels[value]}</option>)}</select></label>}
    <label>وصف الحالة<textarea required minLength={5} maxLength={2000} name="description" defaultValue={report.description} className="form-input" /></label>
    {report.location && <>
      <label>خط العرض<input required type="number" step="any" min={-90} max={90} name="latitude" defaultValue={report.location.latitude} dir="ltr" className="form-input" /></label>
      <label>خط الطول<input required type="number" step="any" min={-180} max={180} name="longitude" defaultValue={report.location.longitude} dir="ltr" className="form-input" /></label>
      <label>وصف العنوان (اختياري)<input maxLength={300} name="address" defaultValue={report.location.address ?? ""} className="form-input" /></label>
    </>}
    <button className="action" disabled={busy}>{busy ? "جارٍ الحفظ…" : "حفظ التعديلات"}</button>
  </form></details>;
}

function ReportReview({ report, canEdit, refresh }: { report: Report; canEdit: boolean; refresh: () => Promise<void> }) {
  const [category, setCategory] = useState(report.category);
  const [priority, setPriority] = useState<Priority>(report.priority ?? "medium");
  const [candidates, setCandidates] = useState<Awaited<ReturnType<typeof getCandidates>> | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    setCategory(report.category);
    setPriority(report.priority ?? "medium");
    setCandidates(null);
  }, [report.id, report.status, report.category, report.priority]);
  // Keep the success message when an action changes the status of the same report.
  useEffect(() => { setMessage(""); }, [report.id]);

  async function act(fn: () => Promise<unknown>, success: string) {
    setBusy(true);
    setMessage("");
    try {
      await fn();
      await refresh();
      setMessage(success);
    } catch (reason) {
      setMessage(reason instanceof Error ? reason.message : "تعذّر تحديث البلاغ.");
    } finally {
      setBusy(false);
    }
  }

  async function loadCandidates() {
    setBusy(true);
    setMessage("");
    try {
      setCandidates(await getCandidates(report.id));
    } catch (reason) {
      setMessage(reason instanceof Error ? reason.message : "تعذّر تحميل المركبات المتاحة.");
    } finally {
      setBusy(false);
    }
  }

  async function assign(ambulanceId: number) {
    setBusy(true);
    setMessage("");
    try {
      await assignAmbulance(report.id, ambulanceId);
      setCandidates(null);
      await refresh();
      setMessage("تم إسناد المركبة.");
    } catch (reason) {
      if (reason instanceof ApiRequestError && reason.status === 409) await reloadAfterConflict();
      else setMessage(reason instanceof Error ? reason.message : "تعذّر إسناد المركبة.");
    } finally {
      setBusy(false);
    }
  }

  // The vehicle or the report changed after the list was loaded, so the old list must not stay on screen.
  async function reloadAfterConflict() {
    const conflict = "تعذّر الإسناد لأن حالة المركبة أو البلاغ تغيّرت.";
    setCandidates(null);
    try {
      await refresh();
      setCandidates(await getCandidates(report.id));
      setMessage(`${conflict} تم تحديث القائمة، اختر مركبة من جديد.`);
    } catch (reason) {
      // A second conflict means the report itself can no longer be assigned.
      const closed = reason instanceof ApiRequestError && reason.status === 409;
      setMessage(closed ? `${conflict} لم يعد البلاغ متاحًا للإسناد.` : `${conflict} تعذّر تحديث القائمة، أعد المحاولة.`);
    }
  }

  return <article className="card my-6">
    <div className="mb-3 flex flex-wrap items-center gap-3">
      <h2 className="page-title mb-0">تفاصيل البلاغ #{report.id}</h2>
      <StatusBadge status={report.status} />
      {report.priority && <PriorityBadge priority={report.priority} />}
    </div>
    <p>{report.description}</p>
    <p className="mt-2">الهاتف: <span dir="ltr">{report.contact_phone}</span></p>
    {report.location && <>
      <p>الموقع: {report.location.latitude}, {report.location.longitude} · المصدر: {report.location.source === "gps" ? "GPS" : "يدوي"}{report.location.accuracy != null && ` · دقة تقريبية ${Math.round(report.location.accuracy)} متر`}</p>
      {report.location.address && <p>العنوان: {report.location.address}</p>}
      <ReportLocationMap latitude={report.location.latitude} longitude={report.location.longitude} />
    </>}

    {canEdit && !["completed", "cancelled"].includes(report.status) && <EditReport key={`${report.id}-${report.updated_at}`} report={report} busy={busy} onSave={(input) => {
      if (Object.keys(input).length === 0) { setMessage("لا توجد تعديلات للحفظ."); return; }
      void act(async () => {
        await updateReport(report.id, input);
        setCandidates(null); // The ranking depends on the location.
      }, "تم حفظ تعديلات البلاغ.");
    }} />}

    {report.status === "pending" && <div className="my-4 flex flex-wrap items-end gap-3">
      <label>نوع البلاغ<select className="form-input" value={category} onChange={(event) => setCategory(event.target.value as Category)}>{categories.map((value) => <option key={value} value={value}>{categoryLabels[value]}</option>)}</select></label>
      <label>الأولوية<select className="form-input" value={priority} onChange={(event) => setPriority(event.target.value as Priority)}>{priorities.map((value) => <option key={value} value={value}>{priorityLabels[value]}</option>)}</select></label>
      <button type="button" className="action" disabled={busy} onClick={() => act(() => reviewReport(report.id, category, priority), "تم حفظ التقييم.")}>{busy ? "جارٍ الحفظ…" : "حفظ التقييم"}</button>
    </div>}

    {report.status === "reviewed" && <button type="button" className="action my-3" disabled={busy} onClick={loadCandidates}>{busy ? "جارٍ تحميل المركبات…" : "عرض المركبات المتاحة"}</button>}
    {candidates && <section aria-label="المركبات المتاحة" className="my-3">
      <p>طريقة الترتيب: {candidates.ranking_method === "distance" ? "المسافة" : "زمن الطريق"}</p>
      {candidates.candidates.length === 0
        ? <p>لا توجد مركبات متاحة للإسناد حاليًا.</p>
        : candidates.candidates.map((candidate, index) => <article className="list-row" key={candidate.ambulance_id}>
          <p className="font-semibold">{candidate.unit_number} — {candidate.responder_name}{index === 0 && <span className="badge ms-2 bg-emerald-100 text-emerald-900">موصى بها</span>}</p>
          <p>{(candidate.distance_meters / 1000).toFixed(1)} كم{candidate.estimated_duration_seconds !== null && ` · نحو ${Math.round(candidate.estimated_duration_seconds / 60)} دقيقة`}</p>
          <button type="button" className="underline" disabled={busy} onClick={() => assign(candidate.ambulance_id)}>{busy ? "جارٍ الإسناد…" : "إسناد المركبة"}</button>
        </article>)}
    </section>}

    <div className="mt-3 flex flex-wrap gap-4">
      {report.active_assignment && ["assigned", "en_route"].includes(report.status) && <button type="button" className="underline" disabled={busy} onClick={() => { if (window.confirm("إلغاء الإسناد وإعادة البلاغ للمراجعة؟")) void act(() => cancelAssignment(report.active_assignment!.id), "أُلغي الإسناد وأُعيد البلاغ للمراجعة."); }}>إلغاء الإسناد وإعادة البلاغ للمراجعة</button>}
      {["pending", "reviewed", "assigned"].includes(report.status) && <button type="button" className="text-red-800 underline" disabled={busy} onClick={() => { if (window.confirm("هل تريد إلغاء هذا البلاغ نهائيًا؟")) void act(() => cancelReport(report.id), "أُلغي البلاغ."); }}>إلغاء البلاغ</button>}
    </div>
    {report.history && <section className="mt-4" aria-label="سجل حالة البلاغ"><h3 className="font-semibold">سجل الحالة</h3>{report.history.map((entry, index) => <p key={`${entry.created_at}-${index}`}>{statusLabels[entry.status]} — {new Date(entry.created_at).toLocaleString("ar-LY")}</p>)}</section>}
    {message && <Notice>{message}</Notice>}
  </article>;
}
export function ParamedicTools({ user, onUserChange }: { user: StaffUser; onUserChange: (user: StaffUser) => void }) {
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState("");
  const query = new URLSearchParams({ page: String(page) });
  if (statusFilter) query.set("status", statusFilter);
  const assignments = useLoad(() => getAssignments(`?${query}`), [query.toString()], 15000);
  const duty = user.responder?.duty_status ?? "off_duty";
  const [dutyBusy, setDutyBusy] = useState(false);
  const [dutyError, setDutyError] = useState("");

  // An administrator can change the allocation after sign-in.
  useEffect(() => {
    let active = true;
    getCurrentUser().then((current) => active && onUserChange(current)).catch(() => {
      // Keep the known profile. An expired session is handled by App.
    });
    return () => { active = false; };
  }, []);

  async function progress(assignment: Assignment, status: "en_route" | "arrived" | "completed") {
    await progressAssignment(assignment.id, status);
    assignments.refresh();
  }

  async function updateDuty(value: "on_duty" | "off_duty") {
    setDutyBusy(true);
    setDutyError("");
    try {
      const responder = await setDuty(value);
      onUserChange({ ...user, responder });
    } catch (reason) {
      setDutyError(reason instanceof Error ? reason.message : "تعذّر تحديث المناوبة.");
    } finally {
      setDutyBusy(false);
    }
  }

  return <section>
    <h1 className="page-title">مهامي</h1>
    <label className="block max-w-sm">حالة المناوبة
      <select className="form-input" value={duty} disabled={dutyBusy} onChange={(event) => void updateDuty(event.target.value as "on_duty" | "off_duty")}>
        <option value="off_duty">خارج المناوبة</option>
        <option value="on_duty">في المناوبة</option>
      </select>
    </label>
    {dutyBusy && <p role="status">جارٍ تحديث حالة المناوبة…</p>}
    {dutyError && <p role="alert">{dutyError}</p>}
    {user.responder?.ambulance
      ? <LocationUpdate ambulance={user.responder.ambulance} />
      : <p className="my-4 rounded bg-amber-50 p-3">لا توجد مركبة مخصصة لهذا الحساب حاليًا. تواصل مع المدير إذا كنت تحتاج إلى تخصيص.</p>}
    <label className="my-4 block max-w-sm">تصفية المهام
      <select className="form-input" value={statusFilter} onChange={(event) => { setStatusFilter(event.target.value); setPage(1); }}>
        <option value="">الكل</option>
        <option value="active">نشطة</option>
        <option value="completed">مكتملة</option>
        <option value="cancelled">ملغاة</option>
      </select>
    </label>
    <Loading active={assignments.loading} hasData={assignments.data !== null} />
    {Boolean(assignments.error) && <ErrorMessage error={assignments.error} onRetry={assignments.refresh} />}
    {assignments.data?.items.length === 0 && <p>لا توجد مهام مسندة.</p>}
    {assignments.data?.items.map((assignment) => <AssignmentRow key={assignment.id} assignment={assignment} progress={progress} />)}
    {assignments.data && <PageNav data={assignments.data} onPage={setPage} />}
  </section>;
}

function AssignmentRow({ assignment, progress }: { assignment: Assignment; progress: (assignment: Assignment, status: "en_route" | "arrived" | "completed") => Promise<void> }) {
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState("");
  const [routeBusy, setRouteBusy] = useState(false);
  const [reportBusy, setReportBusy] = useState(false);
  const [progressBusy, setProgressBusy] = useState(false);
  const next: "en_route" | "arrived" | "completed" | null = assignment.report_status === "assigned"
    ? "en_route"
    : assignment.report_status === "en_route"
      ? "arrived"
      : assignment.report_status === "arrived"
        ? "completed"
        : null;

  async function loadRoute() {
    setRouteBusy(true);
    setError("");
    try { setRoute(await getRoute(assignment.id)); }
    catch (reason) { setError(reason instanceof Error ? reason.message : "تعذّر تحميل المسار."); }
    finally { setRouteBusy(false); }
  }

  async function loadReport() {
    setReportBusy(true);
    setError("");
    try { setReport(await getReport(assignment.report_id)); }
    catch (reason) { setError(reason instanceof Error ? reason.message : "تعذّر تحميل تفاصيل البلاغ."); }
    finally { setReportBusy(false); }
  }

  async function updateProgress() {
    if (!next) return;
    setProgressBusy(true);
    setError("");
    try { await progress(assignment, next); }
    catch (reason) { setError(reason instanceof Error ? reason.message : "تعذّر تحديث المهمة."); }
    finally { setProgressBusy(false); }
  }

  return <article className="list-row">
    <div className="flex flex-wrap items-center gap-3">
      <h2 className="font-bold">{assignment.unit_number} · البلاغ #{assignment.report_id}</h2>
      <StatusBadge status={assignment.report_status} />
    </div>
    <p className="mt-1 text-sm text-slate-600">وقت الإسناد: <time dateTime={assignment.assigned_at}>{new Date(assignment.assigned_at).toLocaleString("ar-LY")}</time></p>
    {assignment.status === "active" && <div className="my-3 flex flex-wrap gap-4">
      <button type="button" className="underline" disabled={routeBusy} onClick={() => void loadRoute()}>{routeBusy ? "جارٍ تحميل المسار…" : "عرض المسار"}</button>
      <button type="button" className="underline" disabled={reportBusy} onClick={() => void loadReport()}>{reportBusy ? "جارٍ تحميل البلاغ…" : "تفاصيل البلاغ"}</button>
    </div>}
    {route && <div className="mt-3">
      <h3 className="font-semibold">{route.available ? "المسار متاح" : "المسار غير متاح"}</h3>
      {route.distance_meters !== null && <p>المسافة التقريبية: {(route.distance_meters / 1000).toFixed(1)} كم</p>}
      {route.estimated_duration_seconds !== null && <p>الوقت التقريبي: {Math.round(route.estimated_duration_seconds / 60)} دقيقة</p>}
      {!route.available && <p>تعذّر حساب المسار حاليًا. استخدم الموقعين الموضحين على الخريطة.</p>}
      <AssignmentRouteMap route={route} />
      <p>موقع الانطلاق: {route.origin.latitude}, {route.origin.longitude}</p>
      <p>موقع البلاغ: {route.destination.latitude}, {route.destination.longitude}</p>
      <p>آخر تسجيل لموقع المركبة: <time dateTime={route.origin_updated_at}>{new Date(route.origin_updated_at).toLocaleString("ar-LY")}</time>. هذا ليس موقعًا مباشرًا.</p>
    </div>}
    {report && <div className="mt-3 border-t pt-3">
      <p>{report.description}</p>
      <p>هاتف التواصل: <span dir="ltr">{report.contact_phone}</span></p>
      <p>الموقع: {report.location?.latitude}, {report.location?.longitude}</p>
      {report.location?.address && <p>العنوان: {report.location.address}</p>}
      {report.location && <ReportLocationMap latitude={report.location.latitude} longitude={report.location.longitude} />}
    </div>}
    {error && <p role="alert" className="mt-3 text-red-800">{error}</p>}
    {next && <button type="button" className="action mt-3" disabled={progressBusy} onClick={() => void updateProgress()}>{progressBusy ? "جارٍ الحفظ…" : next === "en_route" ? "قبول والانطلاق" : next === "arrived" ? "تسجيل الوصول" : "إكمال المهمة"}</button>}
  </article>;
}
function LocationUpdate({ ambulance, onUpdated }: { ambulance: { id: number; unit_number: string }; onUpdated?: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [locating, setLocating] = useState(false);
  const [latitude, setLatitude] = useState("");
  const [longitude, setLongitude] = useState("");
  function locateMe() {
    if (!navigator.geolocation) {
      setMessage("هذا المتصفح لا يوفر تحديد الموقع. أدخل الإحداثيات يدويًا.");
      return;
    }
    setLocating(true);
    setMessage("");
    navigator.geolocation.getCurrentPosition(({ coords }) => {
      setLatitude(coords.latitude.toFixed(6));
      setLongitude(coords.longitude.toFixed(6));
      setLocating(false);
    }, (reason) => {
      setMessage(reason.code === reason.PERMISSION_DENIED
        ? "لم يُسمح باستخدام الموقع. فعّل الإذن أو أدخل الإحداثيات يدويًا."
        : reason.code === reason.POSITION_UNAVAILABLE
          ? "تعذّر تحديد الموقع الحالي. أدخل الإحداثيات يدويًا."
          : "انتهت مهلة تحديد الموقع. حاول مجددًا أو أدخل الإحداثيات يدويًا.");
      setLocating(false);
    }, { enableHighAccuracy: true, timeout: 10000, maximumAge: 0 });
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true); setMessage("");
    try {
      await updateAmbulanceLocation(ambulance.id, Number(latitude), Number(longitude));
      setMessage("تم تحديث موقع المركبة.");
      setLatitude("");
      setLongitude("");
      onUpdated?.();
    } catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تحديث الموقع."); }
    finally { setBusy(false); }
  }
  return <details className="my-5"><summary className="cursor-pointer font-semibold">تحديث موقع {ambulance.unit_number}</summary><p className="my-2">استخدم GPS أو أدخل آخر موقع معروف يدويًا.</p><button type="button" className="mb-2 rounded border border-slate-400 px-3 py-2 underline disabled:opacity-60" disabled={locating} onClick={locateMe}>{locating ? "جارٍ تحديد الموقع…" : "استخدام موقعي الحالي"}</button><form onSubmit={submit} className="form-grid"><label>خط العرض<input required type="number" min="-90" max="90" step="any" name="latitude" value={latitude} onChange={(event) => setLatitude(event.target.value)} className="form-input" /></label><label>خط الطول<input required type="number" min="-180" max="180" step="any" name="longitude" value={longitude} onChange={(event) => setLongitude(event.target.value)} className="form-input" /></label><button disabled={busy} className="action">حفظ الموقع</button></form>{message&&<Notice>{message}</Notice>}</details>;
}

function AssignmentRouteMap({ route }: { route: RouteResult }) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  useEffect(() => {
    if (!element.current) return;
    const origin: L.LatLngTuple = [route.origin.latitude, route.origin.longitude];
    const destination: L.LatLngTuple = [route.destination.latitude, route.destination.longitude];
    const instance = L.map(element.current, { scrollWheelZoom: false });
    addTiles(instance, setTilesFailed);
    L.circleMarker(origin, { radius: 8, color: "#0f766e", fillOpacity: 1 }).bindTooltip("موقع المركبة").addTo(instance);
    L.circleMarker(destination, { radius: 8, color: "#b91c1c", fillOpacity: 1 }).bindTooltip("موقع البلاغ").addTo(instance);
    if (route.available && route.geometry) {
      const points = route.geometry.coordinates.map(([longitude, latitude]) => [latitude, longitude] as L.LatLngTuple);
      if (points.length > 1) L.polyline(points, { color: "#0f766e", weight: 5 }).addTo(instance);
    }
    instance.fitBounds(L.latLngBounds([origin, destination]), { padding: [20, 20], maxZoom: 15 });
    return () => { instance.remove(); };
  }, [route]);
  return <>{tilesFailed && <TilesFailed />}<div ref={element} aria-label="خريطة المركبة والبلاغ والمسار المتاح" className="incident-map my-3" /></>;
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
