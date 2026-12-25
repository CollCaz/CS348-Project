import { useEffect, useState, type FormEvent } from "react";
import {
  ApiRequestError,
  assignAmbulance,
  cancelAssignment,
  cancelReport,
  getCandidates,
  getReport,
  getReports,
  reviewReport,
  updateReport,
  type Category,
  type Priority,
  type Report,
  type ReportUpdate,
  type StaffUser,
} from "../api";
import { categories, priorities, statusLabels, categoryLabels, priorityLabels } from "./labels";
import { StatusBadge, PriorityBadge, Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { ReportLocationMap } from "./maps";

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
  async function refresh() {
    reports.refresh();
    if (selected) setSelected(await getReport(selected.id));
  }
  return (
    <section>
      <h1 className="page-title">إدارة البلاغات</h1>
      <div className="filter-row">
        <label>
          الحالة
          <select
            className="form-input"
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setPage(1);
            }}
          >
            <option value="">الكل</option>
            {Object.entries(statusLabels).map(([key, label]) => (
              <option value={key} key={key}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label>
          النوع
          <select
            className="form-input"
            value={category}
            onChange={(e) => {
              setCategory(e.target.value);
              setPage(1);
            }}
          >
            <option value="">الكل</option>
            {categories.map((value) => (
              <option key={value} value={value}>
                {categoryLabels[value]}
              </option>
            ))}
          </select>
        </label>
        <label>
          الأولوية
          <select
            className="form-input"
            value={priority}
            onChange={(e) => {
              setPriority(e.target.value);
              setPage(1);
            }}
          >
            <option value="">الكل</option>
            {priorities.map((value) => (
              <option key={value} value={value}>
                {priorityLabels[value]}
              </option>
            ))}
          </select>
        </label>
      </div>
      <Loading active={reports.loading} hasData={reports.data !== null} />
      {Boolean(reports.error) && <ErrorMessage error={reports.error} onRetry={reports.refresh} />}
      {reports.data?.items.length === 0 && <p>لا توجد بلاغات تطابق التصفية.</p>}
      {reports.data?.items.map((r) => (
        <button
          key={r.id}
          className={`list-row flex w-full cursor-pointer flex-wrap items-center gap-3 text-start hover:border-teal-600 ${selected?.id === r.id ? "border-teal-700 bg-teal-50/50" : ""}`}
          onClick={async () => {
            try {
              setSelected(await getReport(r.id));
              setError(null);
            } catch (e) {
              setError(e);
            }
          }}
        >
          <strong>
            #{r.id} · {categoryLabels[r.category]}
          </strong>
          <StatusBadge status={r.status} />
          {r.priority && <PriorityBadge priority={r.priority} />}
        </button>
      ))}
      {Boolean(error) && <ErrorMessage error={error} />}
      {selected && <ReportReview report={selected} canEdit={user.role === "admin"} refresh={refresh} />}
      {reports.data && <PageNav data={reports.data} onPage={setPage} />}
    </section>
  );
}

function EditReport({
  report,
  busy,
  onSave,
}: {
  report: Report;
  busy: boolean;
  onSave: (input: ReportUpdate) => void;
}) {
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const text = (name: string) => String(form.get(name)).trim();
    // Send only what changed, so an untouched GPS location keeps its source and accuracy.
    const input: ReportUpdate = {};
    if (text("contact_phone") !== report.contact_phone) input.contact_phone = text("contact_phone");
    if (text("description") !== report.description) input.description = text("description");
    if (text("category") !== report.category) input.category = text("category") as Category;
    if (report.priority && text("priority") !== report.priority)
      input.priority = text("priority") as Priority;
    if (report.location) {
      const latitude = Number(text("latitude"));
      const longitude = Number(text("longitude"));
      const address = text("address") || null;
      const moved = latitude !== report.location.latitude || longitude !== report.location.longitude;
      if (moved) input.location = { latitude, longitude, source: "manual", accuracy: null, address };
      else if (address !== (report.location.address ?? null))
        input.location = { ...report.location, address };
    }
    onSave(input);
  }
  return (
    <details className="my-4">
      <summary className="cursor-pointer underline">تعديل بيانات البلاغ</summary>
      <form onSubmit={submit} className="form-grid mt-2">
        <label>
          رقم الهاتف
          <input
            required
            minLength={3}
            maxLength={20}
            name="contact_phone"
            defaultValue={report.contact_phone}
            dir="ltr"
            className="form-input"
          />
        </label>
        <label>
          نوع البلاغ
          <select name="category" defaultValue={report.category} className="form-input">
            {categories.map((value) => (
              <option key={value} value={value}>
                {categoryLabels[value]}
              </option>
            ))}
          </select>
        </label>
        {report.priority && (
          <label>
            الأولوية
            <select name="priority" defaultValue={report.priority} className="form-input">
              {priorities.map((value) => (
                <option key={value} value={value}>
                  {priorityLabels[value]}
                </option>
              ))}
            </select>
          </label>
        )}
        <label>
          وصف الحالة
          <textarea
            required
            minLength={5}
            maxLength={2000}
            name="description"
            defaultValue={report.description}
            className="form-input"
          />
        </label>
        {report.location && (
          <>
            <label>
              خط العرض
              <input
                required
                type="number"
                step="any"
                min={-90}
                max={90}
                name="latitude"
                defaultValue={report.location.latitude}
                dir="ltr"
                className="form-input"
              />
            </label>
            <label>
              خط الطول
              <input
                required
                type="number"
                step="any"
                min={-180}
                max={180}
                name="longitude"
                defaultValue={report.location.longitude}
                dir="ltr"
                className="form-input"
              />
            </label>
            <label>
              وصف العنوان (اختياري)
              <input
                maxLength={300}
                name="address"
                defaultValue={report.location.address ?? ""}
                className="form-input"
              />
            </label>
          </>
        )}
        <button className="action" disabled={busy}>
          {busy ? "جارٍ الحفظ…" : "حفظ التعديلات"}
        </button>
      </form>
    </details>
  );
}

function ReportReview({
  report,
  canEdit,
  refresh,
}: {
  report: Report;
  canEdit: boolean;
  refresh: () => Promise<void>;
}) {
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
  useEffect(() => {
    setMessage("");
  }, [report.id]);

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
      setMessage(
        closed ? `${conflict} لم يعد البلاغ متاحًا للإسناد.` : `${conflict} تعذّر تحديث القائمة، أعد المحاولة.`,
      );
    }
  }

  return (
    <article className="card my-6">
      <div className="mb-3 flex flex-wrap items-center gap-3">
        <h2 className="page-title mb-0">تفاصيل البلاغ #{report.id}</h2>
        <StatusBadge status={report.status} />
        {report.priority && <PriorityBadge priority={report.priority} />}
      </div>
      <p>{report.description}</p>
      <p className="mt-2">
        الهاتف: <span dir="ltr">{report.contact_phone}</span>
      </p>
      {report.location && (
        <>
          <p>
            الموقع: {report.location.latitude}, {report.location.longitude} · المصدر:{" "}
            {report.location.source === "gps" ? "GPS" : "يدوي"}
            {report.location.accuracy != null && ` · دقة تقريبية ${Math.round(report.location.accuracy)} متر`}
          </p>
          {report.location.address && <p>العنوان: {report.location.address}</p>}
          <ReportLocationMap latitude={report.location.latitude} longitude={report.location.longitude} />
        </>
      )}

      {canEdit && !["completed", "cancelled"].includes(report.status) && (
        <EditReport
          key={`${report.id}-${report.updated_at}`}
          report={report}
          busy={busy}
          onSave={(input) => {
            if (Object.keys(input).length === 0) {
              setMessage("لا توجد تعديلات للحفظ.");
              return;
            }
            void act(async () => {
              await updateReport(report.id, input);
              setCandidates(null); // The ranking depends on the location.
            }, "تم حفظ تعديلات البلاغ.");
          }}
        />
      )}

      {report.status === "pending" && (
        <div className="my-4 flex flex-wrap items-end gap-3">
          <label>
            نوع البلاغ
            <select
              className="form-input"
              value={category}
              onChange={(event) => setCategory(event.target.value as Category)}
            >
              {categories.map((value) => (
                <option key={value} value={value}>
                  {categoryLabels[value]}
                </option>
              ))}
            </select>
          </label>
          <label>
            الأولوية
            <select
              className="form-input"
              value={priority}
              onChange={(event) => setPriority(event.target.value as Priority)}
            >
              {priorities.map((value) => (
                <option key={value} value={value}>
                  {priorityLabels[value]}
                </option>
              ))}
            </select>
          </label>
          <button
            type="button"
            className="action"
            disabled={busy}
            onClick={() => act(() => reviewReport(report.id, category, priority), "تم حفظ التقييم.")}
          >
            {busy ? "جارٍ الحفظ…" : "حفظ التقييم"}
          </button>
        </div>
      )}

      {report.status === "reviewed" && (
        <button type="button" className="action my-3" disabled={busy} onClick={loadCandidates}>
          {busy ? "جارٍ تحميل المركبات…" : "عرض المركبات المتاحة"}
        </button>
      )}
      {candidates && (
        <section aria-label="المركبات المتاحة" className="my-3">
          <p>طريقة الترتيب: {candidates.ranking_method === "distance" ? "المسافة" : "زمن الطريق"}</p>
          {candidates.candidates.length === 0 ? (
            <p>لا توجد مركبات متاحة للإسناد حاليًا.</p>
          ) : (
            candidates.candidates.map((candidate, index) => (
              <article className="list-row" key={candidate.ambulance_id}>
                <p className="font-semibold">
                  {candidate.unit_number} — {candidate.responder_name}
                  {index === 0 && (
                    <span className="badge ms-2 bg-emerald-100 text-emerald-900">موصى بها</span>
                  )}
                </p>
                <p>
                  {(candidate.distance_meters / 1000).toFixed(1)} كم
                  {candidate.estimated_duration_seconds !== null &&
                    ` · نحو ${Math.round(candidate.estimated_duration_seconds / 60)} دقيقة`}
                </p>
                <button
                  type="button"
                  className="underline"
                  disabled={busy}
                  onClick={() => assign(candidate.ambulance_id)}
                >
                  {busy ? "جارٍ الإسناد…" : "إسناد المركبة"}
                </button>
              </article>
            ))
          )}
        </section>
      )}

      <div className="mt-3 flex flex-wrap gap-4">
        {report.active_assignment && ["assigned", "en_route"].includes(report.status) && (
          <button
            type="button"
            className="underline"
            disabled={busy}
            onClick={() => {
              if (window.confirm("إلغاء الإسناد وإعادة البلاغ للمراجعة؟"))
                void act(
                  () => cancelAssignment(report.active_assignment!.id),
                  "أُلغي الإسناد وأُعيد البلاغ للمراجعة.",
                );
            }}
          >
            إلغاء الإسناد وإعادة البلاغ للمراجعة
          </button>
        )}
        {["pending", "reviewed", "assigned"].includes(report.status) && (
          <button
            type="button"
            className="text-red-800 underline"
            disabled={busy}
            onClick={() => {
              if (window.confirm("هل تريد إلغاء هذا البلاغ نهائيًا؟"))
                void act(() => cancelReport(report.id), "أُلغي البلاغ.");
            }}
          >
            إلغاء البلاغ
          </button>
        )}
      </div>
      {report.history && (
        <section className="mt-4" aria-label="سجل حالة البلاغ">
          <h3 className="font-semibold">سجل الحالة</h3>
          {report.history.map((entry, index) => (
            <p key={`${entry.created_at}-${index}`}>
              {statusLabels[entry.status]} — {new Date(entry.created_at).toLocaleString("ar-LY")}
            </p>
          ))}
        </section>
      )}
      {message && <Notice>{message}</Notice>}
    </article>
  );
}
