import { useEffect, useState, type FormEvent } from "react";
import { getDonations, submitReport, trackReport, type Category } from "../api";
import { categories, categoryLabels } from "./labels";
import { StatusBadge, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { type CoordinateInput, IncidentMap } from "./maps";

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
        const message =
          reason.code === reason.PERMISSION_DENIED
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
    setBusy(true);
    setError(null);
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
    } catch (reason) {
      setError(reason);
    } finally {
      setBusy(false);
    }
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
  if (receipt)
    return (
      <section className="card border-teal-200 bg-teal-50">
        <h2 className="text-xl font-bold text-teal-900">تم استلام البلاغ</h2>
        <p className="mt-1">احتفظ برقم المرجع لمتابعة الحالة.</p>
        <code
          dir="ltr"
          className="my-4 block break-all rounded-lg border border-teal-200 bg-white p-3 text-center text-lg font-bold"
        >
          {receipt.reference}
        </code>
        <div className="flex flex-wrap gap-3">
          <button type="button" className="action" onClick={copyReference}>
            نسخ رقم المرجع
          </button>
          {onTrackReference && (
            <button
              type="button"
              className="secondary-action"
              onClick={() => onTrackReference(receipt.reference)}
            >
              متابعة هذا البلاغ
            </button>
          )}
          <button
            type="button"
            className="secondary-action"
            onClick={() => {
              setReceipt(null);
              setCopied(false);
              setCopyMessage("");
              setCoordinates({ latitude: "", longitude: "" });
              setLocationSource("manual");
              setAccuracy(undefined);
              setLocationError("");
            }}
          >
            تقديم بلاغ آخر
          </button>
        </div>
        {copyMessage && (
          <p role="status" className={`mt-3 font-semibold ${copied ? "text-teal-800" : "text-red-800"}`}>
            {copyMessage}
          </p>
        )}
      </section>
    );
  return (
    <form className="space-y-4" onSubmit={submit}>
      <label className="block">
        رقم الهاتف
        <input required name="contact_phone" minLength={3} maxLength={20} className="form-input" />
      </label>
      <label className="block">
        نوع البلاغ
        <select name="category" className="form-input">
          {categories.map((value) => (
            <option key={value} value={value}>
              {categoryLabels[value]}
            </option>
          ))}
        </select>
      </label>
      <label className="block">
        وصف الحالة
        <textarea required name="description" minLength={5} maxLength={2000} className="form-input" />
      </label>
      <fieldset className="space-y-3">
        <legend className="font-bold">موقع الحادث</legend>
        <p>اختر نقطة على الخريطة أو أدخل الإحداثيات. يمكنك أيضًا استخدام موقع الجهاز.</p>
        <IncidentMap coordinates={coordinates} onChange={setManualCoordinates} />
        <p className="text-sm text-slate-600">
          © مساهمو OpenStreetMap. إذا تعذّر تحميل الخريطة، أدخل الإحداثيات أدناه.
        </p>
        <button
          type="button"
          className="rounded border border-slate-400 px-3 py-2 underline disabled:opacity-60"
          disabled={locating}
          onClick={locateMe}
        >
          {locating ? "جارٍ تحديد الموقع…" : "استخدام موقعي الحالي"}
        </button>
        {locationSource === "gps" && accuracy !== undefined && (
          <p role="status">مصدر الموقع GPS · دقة تقريبية {Math.round(accuracy)} متر</p>
        )}
        {locationError && <p role="alert">{locationError}</p>}
        <label className="block">
          خط العرض
          <input
            required
            name="latitude"
            type="number"
            min="-90"
            max="90"
            step="any"
            value={coordinates.latitude}
            onChange={(event) => setManualCoordinates({ ...coordinates, latitude: event.target.value })}
            className="form-input"
          />
        </label>
        <label className="block">
          خط الطول
          <input
            required
            name="longitude"
            type="number"
            min="-180"
            max="180"
            step="any"
            value={coordinates.longitude}
            onChange={(event) => setManualCoordinates({ ...coordinates, longitude: event.target.value })}
            className="form-input"
          />
        </label>
        <label className="block">
          وصف العنوان (اختياري)
          <input name="address" maxLength={300} className="form-input" placeholder="مثال: قرب تقاطع ..." />
        </label>
        <p>مصدر الإحداثيات المسجلة: {locationSource === "gps" ? "GPS" : "يدوي"}</p>
      </fieldset>
      {Boolean(error) && <ErrorMessage error={error} />}
      <button disabled={busy} className="action">
        {busy ? "جارٍ الإرسال…" : "إرسال البلاغ التجريبي"}
      </button>
    </form>
  );
}

export function PublicReports() {
  const [reference, setReference] = useState("");
  const [tracking, setTracking] = useState<{ status: string; created_at: string; updated_at: string } | null>(
    null,
  );
  const [trackingReference, setTrackingReference] = useState("");
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  async function lookupReference(value: string) {
    const cleanReference = value.trim();
    if (!cleanReference) {
      setError(new Error("أدخل رقم المرجع."));
      return;
    }
    setBusy(true);
    setError(null);
    try {
      setTracking(await trackReport(cleanReference));
      setReference(cleanReference);
      setTrackingReference(cleanReference);
    } catch (reason) {
      setError(reason);
      setTracking(null);
      setTrackingReference("");
    } finally {
      setBusy(false);
    }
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
  return (
    <div className="space-y-8">
      <section className="card">
        <h1 className="page-title">تقديم بلاغ تجريبي</h1>
        <p className="mb-4 text-slate-700">
          هذا النموذج لا يرسل مساعدة فعلية. في الحالات الطارئة الحقيقية{" "}
          <a className="font-bold underline" href="tel:1412">
            اتصل بمركز طب الطوارئ والدعم: <span dir="ltr">1412</span>
          </a>
          .
        </p>
        <SubmitReport
          onTrackReference={(value) => {
            void lookupReference(value);
          }}
        />
      </section>
      <section className="card">
        <h2 className="page-title">متابعة بلاغ</h2>
        <form onSubmit={track} className="flex flex-wrap items-end gap-3">
          <label className="w-full max-w-md">
            رقم المرجع
            <input
              required
              dir="ltr"
              className="form-input"
              value={reference}
              onChange={(event) => setReference(event.target.value)}
            />
          </label>
          <button className="action" disabled={busy}>
            {busy ? "جارٍ البحث…" : "متابعة"}
          </button>
        </form>
        {Boolean(error) && <ErrorMessage error={error} />}
        {tracking && (
          <div className="mt-4 space-y-1 rounded-lg bg-slate-50 p-4" role="status">
            <p className="flex items-center gap-2">
              الحالة: <StatusBadge status={tracking.status} />
            </p>
            <p>
              تاريخ الإنشاء:{" "}
              <time dateTime={tracking.created_at}>
                {new Date(tracking.created_at).toLocaleString("ar-LY")}
              </time>
            </p>
            <p>
              آخر تحديث:{" "}
              <time dateTime={tracking.updated_at}>
                {new Date(tracking.updated_at).toLocaleString("ar-LY")}
              </time>
            </p>
          </div>
        )}
      </section>
    </div>
  );
}

export function PublicInformation() {
  const [page, setPage] = useState(1);
  const donations = useLoad(() => getDonations(false, `?page=${page}`), [page]);
  return (
    <div className="space-y-10">
      <section>
        <h1 className="page-title">طلبات التبرع بالدم</h1>
        <Loading active={donations.loading} hasData={donations.data !== null} />
        {Boolean(donations.error) && <ErrorMessage error={donations.error} onRetry={donations.refresh} />}
        {donations.data?.items.length === 0 && <p>لا توجد طلبات مفتوحة حاليًا.</p>}
        {donations.data?.items.map((item) => (
          <article className="list-row" key={item.id}>
            <h2 className="font-bold">
              {item.blood_group} — {item.hospital}
            </h2>
            <p>{item.description}</p>
            <p dir="ltr">{item.contact_phone}</p>
          </article>
        ))}
        {donations.data && <PageNav data={donations.data} onPage={setPage} />}
      </section>
      <section>
        <h2 className="page-title">إرشادات أولية</h2>
        <p>
          هذه معلومات عامة ولا تغني عن تقييم المختصين أو طلب المساعدة الطارئة. في ليبيا، اتصل بمركز طب الطوارئ
          والدعم على 1412 عند الحاجة العاجلة.
        </p>
        <ul className="list-disc space-y-2 pe-6">
          <li>
            عند النزيف الخارجي الشديد، اطلب المساعدة عبر 1412 واضغط مباشرة على الجرح بضماد نظيف إن أمكن،
            واستمر بالضغط.
          </li>
          <li>
            للحروق الحرارية، أوقف التعرض للحرارة بأمان وبرّد الحرق بماء جارٍ بارد. أبق بقية الجسم دافئًا. لا تضع
            الثلج أو الزيوت أو معجون الأسنان على الحرق، واطلب الرعاية العاجلة للحروق العميقة أو الكبيرة.
          </li>
        </ul>
        <p className="mt-3">
          مصادر:{" "}
          <a
            className="underline"
            href="https://www.redcross.org/take-a-class/resources/learn-first-aid/bleeding-life-threatening-external"
            target="_blank"
            rel="noreferrer"
          >
            الصليب الأحمر الأمريكي: النزيف الخارجي الشديد
          </a>{" "}
          ·{" "}
          <a
            className="underline"
            href="https://www.who.int/news-room/fact-sheets/detail/burns/"
            target="_blank"
            rel="noreferrer"
          >
            منظمة الصحة العالمية: الحروق
          </a>{" "}
          ·{" "}
          <a className="underline" href="https://emsc.gov.ly/en/contact-us/" target="_blank" rel="noreferrer">
            مركز طب الطوارئ والدعم: رقم 1412
          </a>
        </p>
      </section>
      <section>
        <h2 className="page-title">جهة الطوارئ</h2>
        <p>مركز طب الطوارئ والدعم الليبي يعلن الرقم 1412 للحالات الطارئة.</p>
        <p>
          <a dir="ltr" className="text-xl font-bold underline" href="tel:1412">
            1412 — مركز طب الطوارئ والدعم
          </a>
        </p>
        <a className="underline" href="https://emsc.gov.ly/en/contact-us/" target="_blank" rel="noreferrer">
          المصدر الرسمي: مركز طب الطوارئ والدعم
        </a>
        <p className="mt-2">هذا الموقع تجريبي ولا يتصل بالمركز.</p>
      </section>
    </div>
  );
}
