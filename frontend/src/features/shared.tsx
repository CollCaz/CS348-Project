import { useEffect, useState } from "react";
import { Link } from "react-router";
import { ApiRequestError, type Priority } from "../api";
import { statusLabels, priorityLabels } from "./labels";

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

export function StatusBadge({ status }: { status: string }) {
  return (
    <span className={`badge ${statusTones[status] ?? "bg-slate-100 text-slate-800"}`}>
      {statusLabels[status] ?? status}
    </span>
  );
}

export function PriorityBadge({ priority }: { priority: Priority }) {
  return <span className={`badge ${priorityTones[priority]}`}>{priorityLabels[priority]}</span>;
}

export function Notice({ children }: { children: string }) {
  return (
    <p role="status" className="my-4 rounded bg-slate-100 p-3 text-slate-800">
      {children}
    </p>
  );
}

export function ErrorMessage({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  return (
    <div role="alert" className="my-3 text-red-800">
      <p>{error instanceof Error ? error.message : "تعذّر إكمال الطلب."}</p>
      {error instanceof ApiRequestError && error.status === 401 && (
        <Link className="font-semibold underline" to="/staff/login">
          انتهت الجلسة أو يلزم تسجيل الدخول
        </Link>
      )}
      {onRetry && (
        <button
          type="button"
          className="mt-2 rounded border border-red-800 px-3 py-1 font-semibold underline"
          onClick={onRetry}
        >
          إعادة المحاولة
        </button>
      )}
    </div>
  );
}

export function PageNav({
  data,
  onPage,
}: {
  data: { page: number; limit: number; total: number };
  onPage: (page: number) => void;
}) {
  const pages = Math.max(1, Math.ceil(data.total / data.limit));
  if (pages < 2) return null;
  return (
    <nav aria-label="صفحات النتائج" className="my-4 flex items-center gap-4">
      <button
        className="underline disabled:opacity-50"
        disabled={data.page <= 1}
        onClick={() => onPage(data.page - 1)}
      >
        السابق
      </button>
      <span>
        صفحة {data.page} من {pages}
      </span>
      <button
        className="underline disabled:opacity-50"
        disabled={data.page >= pages}
        onClick={() => onPage(data.page + 1)}
      >
        التالي
      </button>
    </nav>
  );
}

export function Loading({ active, hasData }: { active: boolean; hasData: boolean }) {
  return active && !hasData ? (
    <p role="status" className="my-4">
      جارٍ تحميل البيانات…
    </p>
  ) : null;
}

export function useLoad<T>(load: () => Promise<T>, dependencies: unknown[] = [], pollMs?: number) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [loading, setLoading] = useState(true);
  const [version, refresh] = useState(0);
  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);
    load()
      .then((value) => active && setData(value))
      .catch((reason) => active && setError(reason))
      .finally(() => active && setLoading(false));
    return () => {
      active = false;
    };
  }, [...dependencies, version]);
  useEffect(() => {
    if (!pollMs) return;
    const timer = window.setInterval(() => refresh((value) => value + 1), pollMs);
    return () => window.clearInterval(timer);
  }, [pollMs]);
  return { data, error, loading, refresh: () => refresh((value) => value + 1) };
}
