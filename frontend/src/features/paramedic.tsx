import { useEffect, useState } from "react";
import {
  getAssignments,
  getCurrentUser,
  getReport,
  getRoute,
  progressAssignment,
  setDuty,
  type Assignment,
  type Report,
  type RouteResult,
  type StaffUser,
} from "../api";
import { StatusBadge, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { ReportLocationMap, AssignmentRouteMap } from "./maps";
import { LocationUpdate } from "./LocationUpdate";

export function ParamedicTools({
  user,
  onUserChange,
}: {
  user: StaffUser;
  onUserChange: (user: StaffUser) => void;
}) {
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
    getCurrentUser()
      .then((current) => active && onUserChange(current))
      .catch(() => {
        // Keep the known profile. An expired session is handled by App.
      });
    return () => {
      active = false;
    };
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

  return (
    <section>
      <h1 className="page-title">مهامي</h1>
      <label className="block max-w-sm">
        حالة المناوبة
        <select
          className="form-input"
          value={duty}
          disabled={dutyBusy}
          onChange={(event) => void updateDuty(event.target.value as "on_duty" | "off_duty")}
        >
          <option value="off_duty">خارج المناوبة</option>
          <option value="on_duty">في المناوبة</option>
        </select>
      </label>
      {dutyBusy && <p role="status">جارٍ تحديث حالة المناوبة…</p>}
      {dutyError && <p role="alert">{dutyError}</p>}
      {user.responder?.ambulance ? (
        <LocationUpdate ambulance={user.responder.ambulance} />
      ) : (
        <p className="my-4 rounded bg-amber-50 p-3">
          لا توجد مركبة مخصصة لهذا الحساب حاليًا. تواصل مع المدير إذا كنت تحتاج إلى تخصيص.
        </p>
      )}
      <label className="my-4 block max-w-sm">
        تصفية المهام
        <select
          className="form-input"
          value={statusFilter}
          onChange={(event) => {
            setStatusFilter(event.target.value);
            setPage(1);
          }}
        >
          <option value="">الكل</option>
          <option value="active">نشطة</option>
          <option value="completed">مكتملة</option>
          <option value="cancelled">ملغاة</option>
        </select>
      </label>
      <Loading active={assignments.loading} hasData={assignments.data !== null} />
      {Boolean(assignments.error) && <ErrorMessage error={assignments.error} onRetry={assignments.refresh} />}
      {assignments.data?.items.length === 0 && <p>لا توجد مهام مسندة.</p>}
      {assignments.data?.items.map((assignment) => (
        <AssignmentRow key={assignment.id} assignment={assignment} progress={progress} />
      ))}
      {assignments.data && <PageNav data={assignments.data} onPage={setPage} />}
    </section>
  );
}

function AssignmentRow({
  assignment,
  progress,
}: {
  assignment: Assignment;
  progress: (assignment: Assignment, status: "en_route" | "arrived" | "completed") => Promise<void>;
}) {
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState("");
  const [routeBusy, setRouteBusy] = useState(false);
  const [reportBusy, setReportBusy] = useState(false);
  const [progressBusy, setProgressBusy] = useState(false);
  const next: "en_route" | "arrived" | "completed" | null =
    assignment.report_status === "assigned"
      ? "en_route"
      : assignment.report_status === "en_route"
        ? "arrived"
        : assignment.report_status === "arrived"
          ? "completed"
          : null;

  async function loadRoute() {
    setRouteBusy(true);
    setError("");
    try {
      setRoute(await getRoute(assignment.id));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "تعذّر تحميل المسار.");
    } finally {
      setRouteBusy(false);
    }
  }

  async function loadReport() {
    setReportBusy(true);
    setError("");
    try {
      setReport(await getReport(assignment.report_id));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "تعذّر تحميل تفاصيل البلاغ.");
    } finally {
      setReportBusy(false);
    }
  }

  async function updateProgress() {
    if (!next) return;
    setProgressBusy(true);
    setError("");
    try {
      await progress(assignment, next);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "تعذّر تحديث المهمة.");
    } finally {
      setProgressBusy(false);
    }
  }

  return (
    <article className="list-row">
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="font-bold">
          {assignment.unit_number} · البلاغ #{assignment.report_id}
        </h2>
        <StatusBadge status={assignment.report_status} />
      </div>
      <p className="mt-1 text-sm text-slate-600">
        وقت الإسناد:{" "}
        <time dateTime={assignment.assigned_at}>
          {new Date(assignment.assigned_at).toLocaleString("ar-LY")}
        </time>
      </p>
      {assignment.status === "active" && (
        <div className="my-3 flex flex-wrap gap-4">
          <button type="button" className="underline" disabled={routeBusy} onClick={() => void loadRoute()}>
            {routeBusy ? "جارٍ تحميل المسار…" : "عرض المسار"}
          </button>
          <button type="button" className="underline" disabled={reportBusy} onClick={() => void loadReport()}>
            {reportBusy ? "جارٍ تحميل البلاغ…" : "تفاصيل البلاغ"}
          </button>
        </div>
      )}
      {route && (
        <div className="mt-3">
          <h3 className="font-semibold">{route.available ? "المسار متاح" : "المسار غير متاح"}</h3>
          {route.distance_meters !== null && (
            <p>المسافة التقريبية: {(route.distance_meters / 1000).toFixed(1)} كم</p>
          )}
          {route.estimated_duration_seconds !== null && (
            <p>الوقت التقريبي: {Math.round(route.estimated_duration_seconds / 60)} دقيقة</p>
          )}
          {!route.available && <p>تعذّر حساب المسار حاليًا. استخدم الموقعين الموضحين على الخريطة.</p>}
          <AssignmentRouteMap route={route} />
          <p>
            موقع الانطلاق: {route.origin.latitude}, {route.origin.longitude}
          </p>
          <p>
            موقع البلاغ: {route.destination.latitude}, {route.destination.longitude}
          </p>
          <p>
            آخر تسجيل لموقع المركبة:{" "}
            <time dateTime={route.origin_updated_at}>
              {new Date(route.origin_updated_at).toLocaleString("ar-LY")}
            </time>
            . هذا ليس موقعًا مباشرًا.
          </p>
        </div>
      )}
      {report && (
        <div className="mt-3 border-t pt-3">
          <p>{report.description}</p>
          <p>
            هاتف التواصل: <span dir="ltr">{report.contact_phone}</span>
          </p>
          <p>
            الموقع: {report.location?.latitude}, {report.location?.longitude}
          </p>
          {report.location?.address && <p>العنوان: {report.location.address}</p>}
          {report.location && (
            <ReportLocationMap latitude={report.location.latitude} longitude={report.location.longitude} />
          )}
        </div>
      )}
      {error && (
        <p role="alert" className="mt-3 text-red-800">
          {error}
        </p>
      )}
      {next && (
        <button
          type="button"
          className="action mt-3"
          disabled={progressBusy}
          onClick={() => void updateProgress()}
        >
          {progressBusy
            ? "جارٍ الحفظ…"
            : next === "en_route"
              ? "قبول والانطلاق"
              : next === "arrived"
                ? "تسجيل الوصول"
                : "إكمال المهمة"}
        </button>
      )}
    </article>
  );
}
