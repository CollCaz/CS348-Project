import { useEffect, useState } from "react";
import { Link, Navigate, Route, Routes, useLocation } from "react-router";
import { ApiRequestError, changePassword, getCurrentUser, getHealth, login, logout, sessionExpiredEvent, type StaffUser } from "./api";
import { AdminConsole } from "./features/admin";
import { StaffTools } from "./features/notifications";
import { ParamedicTools } from "./features/paramedic";
import { PublicInformation, PublicReports } from "./features/public";
import { OfficerReports } from "./features/reports";

const sections = [
  {
    id: "reports",
    title: "البلاغات",
    description: "تقديم بلاغ تجريبي ومتابعة حالته برقم المرجع دون إنشاء حساب.",
  },
  {
    id: "information",
    title: "معلومات عامة",
    description: "طلبات التبرع بالدم، وإرشادات الإسعافات الأولية، وأرقام الطوارئ.",
  },
  {
    id: "staff",
    title: "الموظفون",
    description: "إدارة البلاغات ومهام الإسعاف بحسب صلاحيات كل موظف.",
  },
];

function Header() {
  const { pathname, hash } = useLocation();
  const activeSection = pathname === "/" ? hash.slice(1) : "";

  return (
    <header className="bg-white shadow-xs">
      <div className="mx-auto flex max-w-5xl flex-col gap-3 px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <Link to="/" className="flex w-fit items-center gap-3">
          <svg
            aria-hidden="true"
            className="size-11 shrink-0 rounded-xl bg-teal-800 p-1.5 text-white"
            viewBox="0 0 32 32"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.3"
            strokeLinejoin="round"
            strokeLinecap="round"
          >
            <path d="M3 17h6l4-11 6 20 4-12 2 3h4" />
          </svg>
          <span className="font-bold">
            خدمات الإسعاف والطوارئ
            <span className="block text-sm font-normal text-slate-600">
              جامعة طرابلس
            </span>
          </span>
        </Link>
        <nav
          aria-label="التنقل الرئيسي"
          className="flex flex-wrap gap-2 sm:gap-4"
        >
          {sections.map(({ id, title }) => (
            <Link
              key={id}
              to={`/#${id}`}
              aria-current={activeSection === id ? "location" : undefined}
              className="rounded-lg px-3 py-2 font-semibold text-slate-700 hover:bg-teal-50 hover:text-teal-900"
            >
              {title}
            </Link>
          ))}
        </nav>
      </div>
      <div className="border-y border-amber-200 bg-amber-50 text-amber-950">
        <p className="mx-auto max-w-5xl px-4 py-3 sm:px-6">
          <strong>مشروع جامعي تجريبي.</strong> لا يتصل هذا الموقع بخدمات الطوارئ
          الفعلية ولا يرسل سيارات إسعاف.
        </p>
      </div>
    </header>
  );
}

function StaffNavigation({ user }: { user: StaffUser }) {
  const { pathname } = useLocation();
  const links =
    user.role === "paramedic"
      ? [{ to: "/staff/assignments", label: "مهامي" }]
      : user.role === "officer"
        ? [{ to: "/staff/reports", label: "البلاغات" }]
        : [
            { to: "/staff/reports", label: "البلاغات" },
            { to: "/staff/admin", label: "الإدارة" },
          ];
  links.unshift({ to: "/staff", label: "حسابي" });
  links.push({ to: "/staff/notifications", label: "الإشعارات" });

  return (
    <nav aria-label="خدمات الموظفين" className="mb-6 flex flex-wrap gap-2 border-b border-slate-200 pb-3">
      {links.map(({ to, label }) => (
        <Link key={to} to={to} aria-current={pathname === to ? "page" : undefined} className="tab">
          {label}
        </Link>
      ))}
    </nav>
  );
}

function ServiceDirectory() {
  const [health, setHealth] = useState<"loading" | "ok" | "unavailable">("loading");
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    setHealth("loading");
    const controller = new AbortController();
    getHealth(controller.signal)
      .then(() => setHealth("ok"))
      .catch(() => {
        if (!controller.signal.aborted) setHealth("unavailable");
      });
    return () => controller.abort();
  }, [retry]);

  return (
    <>
      <h1 className="text-2xl font-bold">دليل الخدمات</h1>
      <p className="mt-2 text-slate-600">
        قدّم بلاغًا تجريبيًا أو تابعه، واطّلع على طلبات التبرع بالدم والإرشادات الأولية.
      </p>
      <p role="status" className="mt-3 inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white px-3 py-1 text-sm text-slate-700">
        {health === "loading" && "جارٍ التحقق من اتصال النظام…"}
        {health === "ok" && "● النظام متصل وجاهز."}
        {health === "unavailable" && "● تعذّر الاتصال بالنظام. حاول تحديث الصفحة لاحقًا."}
      </p>
      {health === "unavailable" && <button type="button" className="secondary-action mt-2 ms-3" onClick={() => setRetry((value) => value + 1)}>إعادة المحاولة</button>}
      <div className="mt-6 grid gap-4 sm:grid-cols-3">
        {sections.map(({ id, title, description }) => (
          <section
            key={id}
            id={id}
            aria-labelledby={`${id}-title`}
            tabIndex={-1}
            className="card flex flex-col justify-between focus:border-teal-700"
          >
            <div>
              <h2 id={`${id}-title`} className="text-lg font-bold text-teal-900">
                {title}
              </h2>
              <p className="mt-2 text-slate-700">{description}</p>
            </div>
            <p className="mt-4">
              {id === "reports" && <Link className="action w-full" to="/reports">تقديم أو متابعة بلاغ</Link>}
              {id === "information" && <Link className="secondary-action w-full" to="/information">معلومات التبرع والإرشادات</Link>}
              {id === "staff" && <Link className="secondary-action w-full" to="/staff/login">دخول الموظفين</Link>}
            </p>
          </section>
        ))}
      </div>
    </>
  );
}

function StaffGate({ user, loading, roles, children }: { user: StaffUser | null; loading: boolean; roles: StaffUser["role"][]; children: React.ReactNode }) {
  if (loading) return <p role="status">جارٍ التحقق من الجلسة…</p>;
  if (!user) return <Navigate to="/staff/login" replace />;
  if (!roles.includes(user.role)) return <Navigate to="/staff" replace />;
  return <>{children}</>;
}

function StaffHome({ user, onLogout, onPasswordChanged }: { user: StaffUser; onLogout: () => Promise<void>; onPasswordChanged: () => void }) {
  return <section>
    <h1 className="text-2xl font-bold">مرحبًا، {user.name}</h1>
    <p className="mt-2">نوع الحساب: {({ admin: "مدير", officer: "موظف", paramedic: "مسعف" })[user.role]}</p>
    <AccountSettings onLogout={onLogout} onPasswordChanged={onPasswordChanged} />
  </section>;
}

function AccountSettings({ onLogout, onPasswordChanged }: { onLogout: () => Promise<void>; onPasswordChanged: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); const formElement = event.currentTarget; const form = new FormData(formElement);
    setBusy(true); setMessage("");
    try {
      await changePassword(String(form.get("current_password")), String(form.get("new_password")));
      setMessage("تم تغيير كلمة المرور. سجّل الدخول مجددًا.");
      formElement.reset();
      onPasswordChanged();
    } catch (error) { setMessage(error instanceof Error ? error.message : "تعذّر تغيير كلمة المرور."); }
    finally { setBusy(false); }
  }
  return <details className="mt-8 border-t border-slate-200 pt-4"><summary className="cursor-pointer font-semibold">إعدادات الحساب</summary>
    <form onSubmit={submit} className="form-grid mt-4 max-w-xl"><label>كلمة المرور الحالية<input required type="password" autoComplete="current-password" name="current_password" className="form-input" /></label><label>كلمة المرور الجديدة<input required type="password" autoComplete="new-password" minLength={8} maxLength={128} name="new_password" className="form-input" /></label><button className="action" disabled={busy}>تغيير كلمة المرور</button>{message && <p role="status">{message}</p>}</form>
    <button className="mt-4 rounded border border-slate-400 px-4 py-2 font-semibold" onClick={() => void onLogout()}>تسجيل الخروج</button>
  </details>;
}

function StaffLogin({ onLogin, notice }: { onLogin: (user: StaffUser) => void; notice?: string }) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    setError("");
    try {
      const user = await login(email, password);
      onLogin(user);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "تعذّر تسجيل الدخول.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <section className="card mx-auto max-w-md">
      <h1 className="text-2xl font-bold text-teal-900">دخول الموظفين</h1>
      {notice && <p role="status" className="mt-4 rounded bg-slate-100 p-3 text-slate-800">{notice}</p>}
      <form className="mt-6 space-y-4" onSubmit={submit}>
        <label className="block">
          <span className="font-semibold">البريد الإلكتروني</span>
          <input className="mt-1 block w-full rounded border border-slate-400 px-3 py-2" type="email" autoComplete="username" required value={email} onChange={(event) => setEmail(event.target.value)} />
        </label>
        <label className="block">
          <span className="font-semibold">كلمة المرور</span>
          <input className="mt-1 block w-full rounded border border-slate-400 px-3 py-2" type="password" autoComplete="current-password" required value={password} onChange={(event) => setPassword(event.target.value)} />
        </label>
        {error && <p role="alert">{error}</p>}
        <button className="rounded bg-teal-800 px-4 py-2 font-semibold text-white disabled:opacity-60" disabled={submitting}>
          {submitting ? "جارٍ تسجيل الدخول…" : "تسجيل الدخول"}
        </button>
      </form>
    </section>
  );
}

export default function App() {
  const location = useLocation();
  const [user, setUser] = useState<StaffUser | null>(null);
  const [sessionLoading, setSessionLoading] = useState(true);
  const [sessionError, setSessionError] = useState("");
  const [loginNotice, setLoginNotice] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    getCurrentUser(controller.signal)
      .then(setUser)
      .catch((reason: unknown) => {
        if (!controller.signal.aborted && (!(reason instanceof ApiRequestError) || reason.status !== 401)) {
          setSessionError(reason instanceof Error ? reason.message : "تعذّر التحقق من الجلسة.");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setSessionLoading(false);
      });
    return () => controller.abort();
  }, []);

  // Listen only while signed in, so an anonymous visit or a failed login is not reported as expired.
  const signedIn = user !== null;
  useEffect(() => {
    if (!signedIn) return;
    function expire() {
      setUser(null);
      setSessionError("");
      setLoginNotice("انتهت الجلسة. سجّل الدخول مجددًا.");
    }
    window.addEventListener(sessionExpiredEvent, expire);
    return () => window.removeEventListener(sessionExpiredEvent, expire);
  }, [signedIn]);

  async function signOut() {
    try { await logout(); setUser(null); setSessionError(""); setLoginNotice(""); }
    catch (error) {
      if (error instanceof ApiRequestError && error.status === 401) return;
      setSessionError(error instanceof Error ? error.message : "تعذّر تسجيل الخروج.");
    }
  }
  function passwordChanged() {
    setUser(null);
    setSessionError("");
    setLoginNotice("تم تغيير كلمة المرور. سجّل الدخول مجددًا.");
  }

  useEffect(() => {
    if (location.hash) {
      const target = document.getElementById(location.hash.slice(1));
      target?.focus({ preventScroll: true });
      target?.scrollIntoView({ block: "nearest" });
    }
  }, [location]);

  return (
    <>
      <Link
        to="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:start-2 focus:top-2 focus:bg-white focus:p-3"
      >
        انتقل إلى المحتوى الرئيسي
      </Link>
      <Header />

      <main
        id="content"
        tabIndex={-1}
        className="mx-auto max-w-5xl px-4 py-8 sm:px-6 sm:py-12"
      >
        {user && location.pathname.startsWith("/staff") && <StaffNavigation user={user} />}
        <Routes>
          <Route path="/" element={<ServiceDirectory />} />
          <Route path="/reports" element={<PublicReports />} />
          <Route path="/information" element={<PublicInformation />} />
          <Route path="/staff/login" element={sessionLoading ? <p role="status">جارٍ التحقق من الجلسة…</p> : user ? <Navigate to="/staff" replace /> : <StaffLogin notice={loginNotice} onLogin={(authenticated) => { setUser(authenticated); setSessionError(""); setLoginNotice(""); }} />} />
          <Route
            path="/staff"
            element={
              <StaffGate user={user} loading={sessionLoading} roles={["admin", "officer", "paramedic"]}>
                {user && <StaffHome user={user} onLogout={signOut} onPasswordChanged={passwordChanged} />}
              </StaffGate>
            }
          />
          <Route
            path="/staff/reports"
            element={<StaffGate user={user} loading={sessionLoading} roles={["admin", "officer"]}>{user && <OfficerReports user={user} />}</StaffGate>}
          />
          <Route
            path="/staff/assignments"
            element={<StaffGate user={user} loading={sessionLoading} roles={["paramedic"]}>{user && <ParamedicTools user={user} onUserChange={setUser} />}</StaffGate>}
          />
          <Route
            path="/staff/admin"
            element={<StaffGate user={user} loading={sessionLoading} roles={["admin"]}><AdminConsole /></StaffGate>}
          />
          <Route
            path="/staff/notifications"
            element={<StaffGate user={user} loading={sessionLoading} roles={["admin", "officer", "paramedic"]}>{user && <StaffTools user={user} />}</StaffGate>}
          />
          <Route
            path="*"
            element={
              <>
                <h1 className="text-2xl font-bold">الصفحة غير موجودة</h1>
                <Link
                  to="/#content"
                  className="mt-4 inline-block py-2 text-teal-800 underline"
                >
                  العودة إلى الصفحة الرئيسية
                </Link>
              </>
            }
          />
        </Routes>
        {sessionError && location.pathname.startsWith("/staff") && <p role="alert" className="mt-5 rounded bg-red-50 p-3 text-red-900">تعذّر التحقق من جلسة الموظف: {sessionError}</p>}
      </main>
    </>
  );
}
