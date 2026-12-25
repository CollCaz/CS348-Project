import { useState } from "react";
import { Link } from "react-router";
import { getAuditLogs, getDashboard } from "../api";
import { statusLabels } from "./labels";
import { ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { StaffManagement } from "./staff";
import { fleetLabels, FleetManagement } from "./fleet";
import { DonationManagement } from "./donations";

export function AdminConsole() {
  const [view, setView] = useState<"overview" | "staff" | "fleet" | "donations" | "audit">("overview");
  const dashboard = useLoad(() => getDashboard(), [], 15000);
  const tabs = [
    ["overview", "نظرة عامة"],
    ["staff", "الموظفون"],
    ["fleet", "المركبات"],
    ["donations", "التبرع بالدم"],
    ["audit", "سجل التدقيق"],
  ] as const;
  return (
    <section>
      <h1 className="page-title">إدارة النظام</h1>
      <nav aria-label="أقسام الإدارة" className="tab-row">
        {tabs.map(([id, label]) => (
          <button
            key={id}
            aria-current={view === id ? "page" : undefined}
            className="tab"
            onClick={() => setView(id)}
          >
            {label}
          </button>
        ))}
        <Link className="tab" to="/staff/reports">
          البلاغات والإسناد
        </Link>
      </nav>
      {view === "overview" && (
        <section>
          <h2 className="page-title">مؤشرات التشغيل</h2>
          <Loading active={dashboard.loading} hasData={dashboard.data !== null} />
          {Boolean(dashboard.error) && <ErrorMessage error={dashboard.error} onRetry={dashboard.refresh} />}
          {dashboard.data && (
            <>
              <div className="metric-grid">
                {Object.entries(dashboard.data.reports).map(([key, value]) => (
                  <article className="metric" key={key}>
                    <span>{statusLabels[key] ?? key}</span>
                    <strong>{value}</strong>
                  </article>
                ))}
              </div>
              <h3 className="mt-6 font-bold">الأسطول</h3>
              <div className="metric-grid">
                {Object.entries(dashboard.data.fleet).map(([key, value]) => (
                  <article className="metric" key={key}>
                    <span>{fleetLabels[key] ?? key}</span>
                    <strong>{value}</strong>
                  </article>
                ))}
              </div>
            </>
          )}
        </section>
      )}
      {view === "staff" && <StaffManagement />}
      {view === "fleet" && <FleetManagement />}
      {view === "donations" && <DonationManagement />}
      {view === "audit" && <AuditView />}
    </section>
  );
}

function AuditView() {
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState({ user_id: "", action: "", entity_type: "", entity_id: "" });
  const query = new URLSearchParams(Object.entries(filters).filter(([, value]) => value));
  query.set("page", String(page));
  const audit = useLoad(() => getAuditLogs(`?${query}`), [query.toString()]);
  return (
    <section>
      <h2 className="page-title">سجل التدقيق</h2>
      <div className="form-grid">
        {(["user_id", "action", "entity_type", "entity_id"] as const).map((key) => (
          <label key={key}>
            {
              { user_id: "رقم الموظف", action: "الإجراء", entity_type: "نوع السجل", entity_id: "رقم السجل" }[
                key
              ]
            }
            <input
              className="form-input"
              inputMode={key.endsWith("id") ? "numeric" : undefined}
              value={filters[key]}
              onChange={(event) => {
                setFilters({ ...filters, [key]: event.target.value });
                setPage(1);
              }}
            />
          </label>
        ))}
      </div>
      <Loading active={audit.loading} hasData={audit.data !== null} />
      {Boolean(audit.error) && <ErrorMessage error={audit.error} onRetry={audit.refresh} />}
      {audit.data?.items.length === 0 && <p>لا توجد سجلات تطابق التصفية.</p>}
      {audit.data?.items.map((entry) => (
        <article className="list-row" key={entry.id}>
          <p>
            <strong>{entry.action}</strong> · {entry.entity_type} #{entry.entity_id} · الموظف #{entry.user_id}
          </p>
          <time dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString("ar-LY")}</time>
        </article>
      ))}
      {audit.data && <PageNav data={audit.data} onPage={setPage} />}
    </section>
  );
}
