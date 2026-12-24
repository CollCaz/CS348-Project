import { useEffect } from "react";
import { Link, Route, Routes, useLocation } from "react-router";
import { useState } from "react";
import { getHealth } from "./api";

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
    <header>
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
          className="flex flex-wrap justify-between gap-x-2 sm:gap-x-6"
        >
          {sections.map(({ id, title }) => (
            <Link
              key={id}
              to={`/#${id}`}
              aria-current={activeSection === id ? "location" : undefined}
              className="py-2 font-semibold underline-offset-8"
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

function ServiceDirectory() {
  const [health, setHealth] = useState<"loading" | "ok" | "unavailable">("loading");

  useEffect(() => {
    const controller = new AbortController();
    getHealth(controller.signal)
      .then(() => setHealth("ok"))
      .catch(() => {
        if (!controller.signal.aborted) setHealth("unavailable");
      });
    return () => controller.abort();
  }, []);

  return (
    <>
      <h1 className="text-2xl font-bold">دليل الخدمات</h1>
      <p className="mt-2 text-slate-600">
        هذه الخدمات قيد التطوير وغير متاحة للاستخدام حاليًا.
      </p>
      <p role="status" className="mt-3 text-sm text-slate-600">
        {health === "loading" && "جارٍ التحقق من اتصال النظام…"}
        {health === "ok" && "النظام متصل."}
        {health === "unavailable" && "تعذّر الاتصال بالنظام. حاول تحديث الصفحة لاحقًا."}
      </p>
      <div className="-mx-2 mt-6 divide-y divide-slate-200 border-y border-slate-200">
        {sections.map(({ id, title, description }) => (
          <section
            key={id}
            id={id}
            aria-labelledby={`${id}-title`}
            tabIndex={-1}
            className="px-2 py-5 focus:bg-teal-50"
          >
            <h2 id={`${id}-title`} className="text-lg font-bold text-teal-800">
              {title}
            </h2>
            <p className="mt-1 text-slate-700">{description}</p>
          </section>
        ))}
      </div>
    </>
  );
}

export default function App() {
  const location = useLocation();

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
        <Routes>
          <Route path="/" element={<ServiceDirectory />} />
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
      </main>
    </>
  );
}
